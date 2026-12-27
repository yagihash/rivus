package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// batchModule is a module of three directories that share a package with a global (shared): a sets it from its source, b
// reads it into its sink, c has a source and a sink that are not connected. The rules of each directory name its own
// source and sink only, as the rules of a fixture of the bench do.
func batchModule(t *testing.T) (dir string, names []string) {
	t.Helper()
	dir = t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/bt\n\ngo 1.22\n")
	write("shared/shared.go", "package shared\n\nvar last string\n\nfunc Set(v string) { last = v }\nfunc Get() string  { return last }\n")
	body := func(use string) string {
		imp := ""
		if strings.Contains(use, "shared.") {
			imp = "import \"example.com/bt/shared\"\n\n"
		}
		return "package main\n\n" + imp + "func source() string { return \"s\" }\nfunc sink(v string) {}\n\nfunc main() {\n" + use + "}\n"
	}
	write("fx/a/main.go", body("\tshared.Set(source())\n"))
	write("fx/b/main.go", body("\tsink(shared.Get())\n"))
	write("fx/c/main.go", body("\tv := source()\n\tsink(v)\n\tsink(\"x\")\n"))
	names = []string{"a", "b", "c"}
	for _, n := range names {
		write(n+".yaml", fmt.Sprintf("model: test/batch_%[1]s\nlanguage: go\nlabels:\n  value_from: [{name: test/source.t, means: t}]\n  used_as: [{name: test/sink.t, means: t}]\nentries:\n- function: example.com/bt/fx/%[1]s.source\n  value_from: [{label: test/source.t, at: result}]\n- function: example.com/bt/fx/%[1]s.sink\n  used_as: [{label: test/sink.t, at: arg0}]\n", n))
		write(n+".rules.yaml", "rules:\n- rule: t\n  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.t}]}]\n")
	}
	return dir, names
}

// withoutClocks leaves out of a report what a clock or the memory decides: the same analysis has other values in them.
func withoutClocks(t *testing.T, report []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(report, &m); err != nil {
		t.Fatal(err)
	}
	s := m["summary"].(map[string]any)
	for _, k := range []string{"memory_peak_bytes", "live_heap_max_bytes", "gc_cpu_fraction", "memory_phases"} {
		delete(s, k)
	}
	st := m["stats"].(map[string]any)
	for _, k := range clockKeys {
		delete(st, k)
	}
	dropClocks(st["extract"]) // extract[].stage_ms
	return m
}

// A batch gives each directory the report that its own run gives, and what one directory reads is not seen by another: b
// reads what a wrote into the shared global, and it has no flow, as when it is analysed alone.
func TestBatchReportsAreThoseOfTheRunsAlone(t *testing.T) {
	t.Parallel()
	dir, names := batchModule(t)
	args := func(n string) []string {
		return []string{"-no-builtin-sources-sinks", "-no-project-rules", "-detail", "summary", "-rules", filepath.Join(dir, n+".yaml"), "-rules", filepath.Join(dir, n+".rules.yaml"), "-C", filepath.Join(dir, "fx", n)}
	}
	type job struct {
		Args   []string `json:"args"`
		Output string   `json:"output"`
	}
	var jobs []job
	for _, n := range names {
		jobs = append(jobs, job{args(n), filepath.Join(dir, n+".out.json")})
	}
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": []string{"./fx/..."}, "jobs": jobs})
	specFile := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	run := func() []byte {
		cmd := exec.Command(binary, "analyze", "-batch", specFile)
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("analyze -batch: %v\n%s", err, stderr.String())
		}
		return out.Bytes()
	}
	first := run()
	var results []struct {
		Output, Error string
		Exit          int
	}
	if err := json.Unmarshal(first, &results); err != nil || len(results) != 3 {
		t.Fatalf("results: %v %s", err, first)
	}
	flows := map[string]int{}
	for i, n := range names {
		if results[i].Exit != 0 || results[i].Error != "" || results[i].Output != jobs[i].Output {
			t.Fatalf("%s: %+v", n, results[i])
		}
		alone, err := exec.Command(binary, append([]string{"analyze"}, args(n)...)...).Output()
		if err != nil {
			t.Fatalf("%s alone: %v", n, err)
		}
		got, err := os.ReadFile(jobs[i].Output)
		if err != nil {
			t.Fatal(err)
		}
		a, b := withoutClocks(t, alone), withoutClocks(t, got)
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if !bytes.Equal(ja, jb) {
			t.Errorf("%s: the report of the batch is not the one of the run alone\nalone: %s\nbatch: %s", n, ja, jb)
		}
		flows[n] = len(withoutClocks(t, got)["findings"].([]any))
	}
	// c has its flow; a has no sink of its own and b no source of its own: the global is not a way from a to b
	if flows["c"] == 0 || flows["a"] != 0 || flows["b"] != 0 {
		t.Errorf("findings per directory: %v", flows)
	}
	// run again: the same reports in the same files
	before, _ := os.ReadFile(jobs[2].Output)
	run()
	after, _ := os.ReadFile(jobs[2].Output)
	if !bytes.Equal(withoutClocksJSON(t, before), withoutClocksJSON(t, after)) {
		t.Errorf("a second run changed the report")
	}
}

func withoutClocksJSON(t *testing.T, report []byte) []byte {
	b, _ := json.Marshal(withoutClocks(t, report))
	return b
}

// A job that fails does not stop the others, and it leaves no report of an earlier run behind.
func TestBatchFailedJobDoesNotStopTheOthers(t *testing.T) {
	t.Parallel()
	dir, _ := batchModule(t)
	stale := filepath.Join(dir, "bad.out.json")
	os.WriteFile(stale, []byte("old"), 0o644)
	spec := fmt.Sprintf(`{"root": %q, "patterns": ["./fx/..."], "jobs": [
	  {"args": ["-rules", "/no/such/file.yaml", "-C", %q], "output": %q},
	  {"args": ["-no-builtin-sources-sinks", "-no-project-rules", "-detail", "summary", "-rules", %q, "-rules", %q, "-C", %q], "output": %q}]}`,
		dir, filepath.Join(dir, "fx", "a"), stale,
		filepath.Join(dir, "c.yaml"), filepath.Join(dir, "c.rules.yaml"), filepath.Join(dir, "fx", "c"), filepath.Join(dir, "ok.out.json"))
	specFile := filepath.Join(dir, "batch.json")
	os.WriteFile(specFile, []byte(spec), 0o644)
	out, err := exec.Command(binary, "analyze", "-batch", specFile).Output()
	if err != nil {
		t.Fatalf("analyze -batch: %v", err)
	}
	var results []struct {
		Error string
		Exit  int
	}
	if err := json.Unmarshal(out, &results); err != nil || len(results) != 2 {
		t.Fatalf("%v %s", err, out)
	}
	if results[0].Exit != 1 || results[0].Error == "" || results[1].Exit != 0 {
		t.Errorf("results: %+v", results)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Errorf("the report of an earlier run is left behind by a job that failed")
	}
	if _, err := os.Stat(filepath.Join(dir, "ok.out.json")); err != nil {
		t.Errorf("the job after the failed one has no report: %v", err)
	}
}

// -batch takes the file and nothing else.
func TestBatchTakesNothingElse(t *testing.T) {
	t.Parallel()
	out, err := exec.Command(binary, "analyze", "-batch", "x.json", "-detail", "summary").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "-batch takes nothing but the file") {
		t.Errorf("%v %s", err, out)
	}
}

// A directory above the patterns of the batch is not served from the load (it holds packages that were not loaded): it is loaded by itself, and its
// flow in the package at its root is found as it is alone.
func TestBatchDirectoryAboveThePatterns(t *testing.T) {
	t.Parallel()
	dir, _ := batchModule(t)
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main\n\nfunc source() string { return \"s\" }\nfunc sink(v string) {}\n\nfunc main() { sink(source()) }\n")
	rules := modelAndRules(t, `model: test/analyze_batch
language: go
labels:
  value_from: [{name: test/source.t, means: a value of t}]
  used_as: [{name: test/sink.t, means: a sink of t}]
entries:
- function: example.com/bt.source
  value_from: [{at: result, label: test/source.t}]
- function: example.com/bt.sink
  used_as: [{at: arg0, label: test/sink.t}]
`, `rules:
- rule: t
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.t}]}]
`)
	args := append([]string{"-no-builtin-sources-sinks", "-no-project-rules", "-detail", "summary", "-C", dir}, rules...)
	outFile := filepath.Join(dir, "root.out.json")
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": []string{"./fx/..."}, "jobs": []map[string]any{{"args": args, "output": outFile}}})
	specFile := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(binary, "analyze", "-batch", specFile).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(withoutClocks(t, got)["findings"].([]any)); n != 1 {
		t.Errorf("findings in the batch: %d, want the 1 that the run alone has", n)
	}
}

func TestBatchRejectsDataAfterTheJSON(t *testing.T) {
	t.Parallel()
	dir, _ := batchModule(t)
	for _, tail := range []string{" {}", " ]", " }", " 1"} {
		specFile := filepath.Join(dir, "batch.json")
		if err := os.WriteFile(specFile, []byte(`{"root": "`+dir+`", "patterns": ["./..."], "jobs": []}`+tail), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(binary, "analyze", "-batch", specFile).CombinedOutput(); err == nil || !strings.Contains(string(out), "after the JSON") {
			t.Errorf("tail %q: want an error about data after the JSON, got %v\n%s", tail, err, out)
		}
	}
}

// The -max-memory of one job is not the limit of the next one.
func TestBatchMemoryLimitDoesNotLeakToTheNextJob(t *testing.T) {
	t.Parallel()
	dir, _ := batchModule(t)
	mk := func(extra ...string) []string {
		args := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-detail", "summary", "-C", filepath.Join(dir, "fx", "c")}
		return append(append(args, ruleFlags("", filepath.Join(dir, "c.yaml"))...), extra...)
	}
	o1, o2 := filepath.Join(dir, "m1.json"), filepath.Join(dir, "m2.json")
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": []string{"./fx/..."}, "jobs": []map[string]any{
		{"args": mk("-max-memory", "3GiB"), "output": o1}, {"args": mk(), "output": o2}}})
	specFile := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "analyze", "-batch", specFile)
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	limit := func(f string) (float64, string) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := withoutClocks(t, b)["summary"].(map[string]any)
		v, _ := s["memory_limit_bytes"].(float64)
		src, _ := s["memory_limit_source"].(string)
		return v, src
	}
	if v, src := limit(o1); v != 3*1024*1024*1024 || src != "flag" {
		t.Errorf("job 1: %v %s", v, src)
	}
	if v, src := limit(o2); v == 3*1024*1024*1024 || src == "flag" {
		t.Errorf("job 2 kept the limit of job 1: %v %s", v, src)
	}
}

// What one job sets for the GC and the memory limit (-max-memory) is not seen by the next: runBatchJob puts both back.
func TestBatchJobPutsBackGCAndMemoryLimit(t *testing.T) {
	resetGC(t)
	t.Setenv("GOGC", "")
	t.Setenv("GOMEMLIMIT", "")
	oldLimit := debug.SetMemoryLimit(-1)
	t.Cleanup(func() { debug.SetMemoryLimit(oldLimit) })
	gcRestore(gcState{base: gogcDefault})
	debug.SetMemoryLimit(math.MaxInt64)

	dir, _ := batchModule(t)
	session, err := gossa.NewSession(dir, []string{"./fx/..."}, gossa.Options{Deps: true})
	if err != nil {
		t.Fatal(err)
	}
	// the job's own run lowers both; its output tells that it ran
	j := batchJob{
		Args:   []string{"-no-builtin-sources-sinks", "-no-project-rules", "-detail", "summary", "-max-memory", "1GiB", "-C", filepath.Join(dir, "fx", "c")},
		Output: filepath.Join(dir, "gc.out.json"),
	}
	r := runBatchJob(j, session)
	if r.Exit != 0 || r.Error != "" {
		t.Fatalf("job: %+v", r)
	}
	var rep struct {
		Summary struct {
			Limit int64 `json:"memory_limit_bytes"`
		} `json:"summary"`
	}
	data, err := os.ReadFile(j.Output)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Limit != 1<<30 {
		t.Fatalf("the job ran with the limit %d, want %d", rep.Summary.Limit, 1<<30)
	}
	if got := currentPercent(); got != gogcDefault {
		t.Errorf("after the job: GC percent %d, want %d", got, gogcDefault)
	}
	if got := debug.SetMemoryLimit(-1); got != math.MaxInt64 {
		t.Errorf("after the job: memory limit %d, want none", got)
	}
}
