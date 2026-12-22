package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestJudge(t *testing.T) {
	cases := []struct {
		name     string
		from, to int64
		ok       bool
		inf      bool
		nilRatio bool
	}{
		{"linear", 100, 200, true, false, false},
		{"exactly the limit", 100, 250, true, false, false},
		{"over the limit", 100, 251, false, false, false},
		{"less than before", 100, 40, true, false, false},
		{"no work at both sizes", 0, 0, true, false, true},
		{"work from nothing", 0, 5, false, true, true},
	}
	for _, c := range cases {
		r := judge("adds_total", 10, 20, c.from, c.to, true, 2.5)
		if r.OK != c.ok || r.Infinite != c.inf || (r.Value == nil) != c.nilRatio {
			t.Errorf("%s: ok=%v inf=%v ratio=%v", c.name, r.OK, r.Infinite, r.Value)
		}
	}
	// a count that is not gated never fails
	if r := judge("functions", 10, 20, 1, 1000, false, 2.5); !r.OK || r.Gated {
		t.Errorf("not gated: %+v", r)
	}
}

func TestRatiosAndFailures(t *testing.T) {
	s := &Shape{Name: "x", Gate: []string{"a"}, Record: []string{"b"}, MaxRatio: 2.5}
	runs := []Run{
		{N: 10, Work: map[string]int64{"a": 100, "b": 1}},
		{N: 20, Work: map[string]int64{"a": 200, "b": 100}},
		{N: 40, Work: map[string]int64{"a": 600, "b": 100000}},
	}
	rs := ratios(s, runs)
	if len(rs) != 4 { // 2 counts x 2 steps
		t.Fatalf("ratios: %d", len(rs))
	}
	f := failures("x", rs)
	if len(f) != 1 || !strings.Contains(f[0], "x: a N=20→40: 200 → 600, ratio 3.000 > limit 2.50") {
		t.Errorf("failures: %q", f)
	}
}

func TestParseOutput(t *testing.T) {
	good := `{"stats":{"duration_ms":7,"reanalyses":3,"passes":2},"summary":{"memory_peak_bytes":99}}`
	r, err := parseOutput(strings.NewReader(good), []string{"reanalyses", "passes"})
	if err != nil || r.Work["reanalyses"] != 3 || r.DurationMS != 7 || r.PeakMemoryBytes != 99 {
		t.Fatalf("%+v %v", r, err)
	}
	for name, in := range map[string]string{
		"missing count": `{"stats":{"passes":2}}`,
		"no stats":      `{"summary":{}}`,
		"not a number":  `{"stats":{"reanalyses":"x","passes":1}}`,
		"not json":      `oops`,
	} {
		if _, err := parseOutput(strings.NewReader(in), []string{"reanalyses", "passes"}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func writeConfig(t *testing.T, s string) string {
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConfig(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"steps":3,"fixed":{"funcs":20},"gate":["adds_total"],"max_ratio":2.5},
	 "shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"fixed":{"pkgs":2}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Shapes[0]
	if got := s.sizes(); len(got) != 3 || got[2] != 40 {
		t.Errorf("sizes %v", got)
	}
	if got := strings.Join(s.genArgs("d", 10), " "); got != "-out d -shapes scc -ring 10 -funcs 20 -pkgs 2" {
		t.Errorf("args %q", got)
	}
	for name, in := range map[string]string{
		"zero shapes":   `{"shapes":[]}`,
		"one size":      `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":1,"gate":["x"],"max_ratio":2}]}`,
		"unknown field": `{"shapes":[],"oops":1}`,
		"no limit":      `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"]}]}`,
	} {
		if _, err := loadConfig(writeConfig(t, in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// A measurement of no shape must fail, not pass.
func TestNoShapeIsAnError(t *testing.T) {
	p := writeConfig(t, `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`)
	if _, err := measureAll(context.Background(), ".", "rivus", p, "nonexistent", "", watchOptions{}); err == nil {
		t.Error("-only with an unknown shape: no error")
	}
}

// An empty element of -only ("scc,") is skipped, not looked up as a shape named "".
func TestOnlySkipsEmptyElements(t *testing.T) {
	all := []Shape{{Name: "scc"}, {Name: "dyn"}}
	got, err := selectShapes(all, "scc,", "c.json")
	if err != nil || len(got) != 1 || got[0].Name != "scc" {
		t.Errorf("scc,: %v, %v", got, err)
	}
	if got, err = selectShapes(all, ", dyn ,,", "c.json"); err != nil || len(got) != 1 || got[0].Name != "dyn" {
		t.Errorf(", dyn ,,: %v, %v", got, err)
	}
	if _, err = selectShapes(all, "scc,x", "c.json"); err == nil {
		t.Error("an unknown shape: no error")
	}
}

// The shipped configuration is valid and gates something.
func TestShippedConfig(t *testing.T) {
	c, err := loadConfig("shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Shapes {
		if len(s.Gate) == 0 {
			t.Errorf("%s gates nothing", s.Name)
		}
	}
}

// A limit of the clock makes the counts depend on the load of the machine: not measured (an error, so exit 2 and no history line).
func TestParseOutputClockLimits(t *testing.T) {
	for name, st := range map[string]string{
		"load_dependent": `"load_dependent":true`,
		"func_timeouts":  `"func_timeouts":1`,
		"run_timeouts":   `"run_timeouts":1`,
		"timed_out":      `"timed_out":true`,
	} {
		in := `{"stats":{"passes":2,` + st + `}}`
		if _, err := parseOutput(strings.NewReader(in), []string{"passes"}); err == nil || !strings.Contains(err.Error(), "clock") {
			t.Errorf("%s: want an error, got %v", name, err)
		}
	}
	if _, err := parseOutput(strings.NewReader(`{"stats":{"passes":2,"load_dependent":false,"func_timeouts":0}}`), []string{"passes"}); err != nil {
		t.Errorf("no limit reached is not an error: %v", err)
	}
}

func TestParseOutputExtractorTimes(t *testing.T) {
	r, err := parseOutput(strings.NewReader(`{"stats":{"passes":2,"extractor_ms":40,"read_ms":0,"ir_bytes":123}}`), []string{"passes", "ir_bytes"})
	if err != nil || r.ExtractorMS == nil || *r.ExtractorMS != 40 || r.ReadMS == nil || *r.ReadMS != 0 || r.Work["ir_bytes"] != 123 {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = parseOutput(strings.NewReader(`{"stats":{"passes":2}}`), []string{"passes"})
	if err != nil || r.ExtractorMS != nil || r.ReadMS != nil {
		t.Errorf("a run with no extractor has no times: %+v %v", r, err)
	}
}

func TestWithStopMemory(t *testing.T) {
	got := strings.Join(withStopMemory([]string{"analyze", "-workers", "1"}, "12GiB"), " ")
	if got != "analyze -stop-memory 12GiB -workers 1" {
		t.Errorf("got %q", got)
	}
	if got := strings.Join(withStopMemory([]string{"analyze"}, ""), " "); got != "analyze" {
		t.Errorf("without a size: %q", got)
	}
}

// A run that rivus stopped (exit 4 and its line on stderr) and one that was killed by a signal are told apart in the error.
func TestExitKind(t *testing.T) {
	stopped := exec.Command("sh", "-c", "exit 4").Run()
	if got := exitKind(stopped, "rivus: stopped by -stop-memory: ..."); !strings.HasPrefix(got, "STOPPED") {
		t.Errorf("stopped: %q", got)
	}
	early := "rivus: stopped by -stop-memory: the memory in use was 9 MiB, at the line of 9 MiB (95% of 10 MiB), at the extract stage; the analysis did not run, so there are no findings (exit code 4)"
	if got := exitKind(stopped, early); !strings.HasPrefix(got, "STOPPED") {
		t.Errorf("stopped before the analysis: %q", got)
	}
	if got := exitKind(stopped, "something else"); got != "exited with code 4" {
		t.Errorf("exit 4 without the line: %q", got)
	}
	killed := exec.Command("sh", "-c", "kill -9 $$").Run()
	if got := exitKind(killed, ""); !strings.HasPrefix(got, "KILLED by signal 9") {
		t.Errorf("killed: %q", got)
	}
}
