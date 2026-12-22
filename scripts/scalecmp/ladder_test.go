package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"
)

func TestParseSizes(t *testing.T) {
	got, err := parseSizes("x1, x2,x4", 50)
	if err != nil || len(got) != 3 || got[0] != 50 || got[2] != 200 {
		t.Fatalf("x sizes: %v %v", got, err)
	}
	if got, err = parseSizes("10,20,35", 50); err != nil || got[2] != 35 {
		t.Fatalf("plain sizes: %v %v", got, err)
	}
	for name, in := range map[string]string{"empty": "", "zero": "0,1", "word": "1,big", "not growing": "4,4", "going down": "x4,x2", "huge": "99999999999"} {
		if _, err := parseSizes(in, 10); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestWithLimits(t *testing.T) {
	got := strings.Join(withLimits([]string{"analyze", "-workers", "1"}, 90*time.Second, "6GiB"), " ")
	if got != "analyze -timeout 1m30s -stop-memory 6GiB -workers 1" {
		t.Errorf("got %q", got)
	}
	if got := strings.Join(withLimits([]string{"analyze"}, 0, ""), " "); got != "analyze" {
		t.Errorf("no limits: %q", got)
	}
}

func TestGrowthKinds(t *testing.T) {
	mk := func(f func(n int64) int64) []Stage {
		var st []Stage
		for _, n := range []int{10, 20, 40, 80} {
			st = append(st, Stage{N: n, Status: StageOK, Work: map[string]int64{"summary_elems": f(int64(n))}})
		}
		return st
	}
	for name, c := range map[string]struct {
		f    func(int64) int64
		kind string
	}{
		"flat":      {func(n int64) int64 { return 7 }, "flat"},
		"linear":    {func(n int64) int64 { return 3 * n }, "linear"},
		"quadratic": {func(n int64) int64 { return n * n }, "quadratic"},
		"cubic":     {func(n int64) int64 { return n * n * n }, "cubic"},
	} {
		g := growthOf(mk(c.f))
		if len(g) != 1 || g[0].Kind != c.kind {
			t.Errorf("%s: %+v", name, g)
		}
	}
	// a stage that did not end ok is not in the fit
	st := mk(func(n int64) int64 { return n })
	st = append(st, Stage{N: 160, Status: StageStoppedMemory, Work: map[string]int64{"summary_elems": 1 << 40}})
	if g := growthOf(st); g[0].Kind != "linear" || g[0].Sizes != 4 {
		t.Errorf("a stopped stage entered the fit: %+v", g)
	}
	if g := growthOf(st[:1]); len(g) != 0 {
		t.Errorf("one size has no growth: %+v", g)
	}
}

// fakeRivus is a rivus that works by the size of the input (the name of its directory ends in <shape>-<n>-<random>) and by $LADDER_FAKE:
// "mem=N" stops by -stop-memory from size N on, "time=N" stops by -timeout, "kill=N" is killed by a signal, "fail=N" exits with 3, "inc=N" is incomplete.
const fakeRivus = `#!/bin/sh
n=$(basename "$PWD" | sed -E 's/^[a-z]+-([0-9]+)-.*/\1/')
echo "$@" > "$PWD/args"
at() { case "$LADDER_FAKE" in $1=*) v=${LADDER_FAKE#$1=}; [ "$n" -ge "$v" ] ;; *) false ;; esac; }
out() { echo '{"stats":{"duration_ms":5,"functions":9,"passes":2,"reanalyses":'$n',"summary_elems":'$((n*n))',"summary_steps":'$n',"adds_total":'$((n*n*n))',"adds_max_single_run":'$((7*n))',"budget_exhausted":0,"func_timeouts":0'"$1"',"summary_sizes":{"max":'$n'}},"summary":{"memory_peak_bytes":1048576,"incomplete_reasons":['"$2"']}}'; }
if at kill; then kill -9 $$; fi
if at fail; then printf 'boom \033[31mred\033]0;title\007 end\n' >&2; exit 3; fi
if at mem; then out ',"memory_stopped":true' '"memory"'; echo "rivus: stopped by -stop-memory" >&2; exit 4; fi
if at time; then out ',"timed_out":true,"run_timeouts":2' '"timeout"'; exit 4; fi
if at inc; then out '' '"pass_limit"'; exit 4; fi
out '' ''
`

const fakeGen = "#!/bin/sh\nexit 0\n"

func runFakeLadder(t *testing.T, fake, sizes string) (*LadderReport, int, string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"rivus": fakeRivus, "goscalegen": fakeGen} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LADDER_FAKE", fake)
	cfg := writeConfig(t, `{"defaults":{"steps":3,"gate":["adds_total"],"max_ratio":2.5},"shapes":[{"name":"scc","gen_shapes":"scc","param":"ring","base":10}]}`)
	// buildTools builds the real goscalegen, which is not what a unit test wants: use the fake one through runLadder's seams
	old := buildToolsFn
	buildToolsFn = func(ctx context.Context, repo, work, benchDir string, shapes []Shape) (*tools, error) {
		return &tools{goscalegen: filepath.Join(dir, "goscalegen")}, nil
	}
	defer func() { buildToolsFn = old }()
	jsonOut := filepath.Join(dir, "ladder.json")
	var md bytes.Buffer
	code, err := runLadder(context.Background(), ".", filepath.Join(dir, "rivus"), cfg, "scc", "", sizes, time.Minute, "6GiB", jsonOut, "", &md)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	var rep LadderReport
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatal(err)
	}
	return &rep, code, md.String()
}

func TestLadderRunsEverySize(t *testing.T) {
	rep, code, md := runFakeLadder(t, "", "x1,x2,x4")
	if code != 0 || rep.StoppedAt != 0 || len(rep.Stages) != 3 || !rep.Done {
		t.Fatalf("code %d, %+v", code, rep)
	}
	if rep.Stages[2].Work["summary_elems"] != 40*40 || rep.Stages[2].Work["summary_max"] != 40 {
		t.Errorf("work: %+v", rep.Stages[2].Work)
	}
	if w := rep.Stages[2].Work; w["adds_total"] != 40*40*40 || w["adds_max_single_run"] != 7*40 {
		t.Errorf("adds: %+v", w)
	}
	kinds := map[string]string{}
	for _, g := range rep.Growth {
		kinds[g.Metric] = g.Kind
	}
	// adds_total can grow faster than the summaries do, so it has a row of its own
	for metric, kind := range map[string]string{"summary_elems": "quadratic", "adds_total": "cubic", "adds_max_single_run": "linear"} {
		if kinds[metric] != kind {
			t.Errorf("growth of %s: %q, want %q", metric, kinds[metric], kind)
		}
	}
	for _, text := range []string{"| reanalyses | adds_total | adds_max_single_run |", "| 64000 | 280 |", "| adds_total | 3.00 | cubic |", "| adds_max_single_run | 1.00 | linear |"} {
		if !strings.Contains(md, text) {
			t.Errorf("markdown has no %q:\n%s", text, md)
		}
	}
	if !strings.Contains(md, "no limit was reached") || !strings.Contains(md, "quadratic") {
		t.Errorf("markdown:\n%s", md)
	}
}

// A limit that is reached ends the ladder, keeps the sizes before it, and is told apart: a flag that stopped rivus, a clock, a signal.
func TestLadderStopsAtTheLimit(t *testing.T) {
	for name, c := range map[string]struct{ fake, status, word string }{
		"memory flag": {"mem=40", StageStoppedMemory, "-stop-memory"},
		"time flag":   {"time=40", StageStoppedTimeout, "-timeout"},
		"signal":      {"kill=40", StageKilled, "KILLED by signal 9"},
		"incomplete":  {"inc=40", StageIncomplete, "pass_limit"},
	} {
		rep, code, md := runFakeLadder(t, c.fake, "x1,x2,x4,x8")
		if code != 0 {
			t.Errorf("%s: a limit is a result, not a failure: exit %d", name, code)
		}
		if len(rep.Stages) != 3 || rep.StoppedAt != 40 || rep.StopKind != c.status || rep.Stages[2].Status != c.status {
			t.Errorf("%s: stages %d, stopped at %d (%s)", name, len(rep.Stages), rep.StoppedAt, rep.StopKind)
			continue
		}
		if rep.Stages[0].Status != StageOK || rep.Stages[1].Status != StageOK {
			t.Errorf("%s: the sizes below the limit are not ok: %+v", name, rep.Stages)
		}
		if !strings.Contains(md, c.word) || !strings.Contains(md, "Stopped at ring=40") {
			t.Errorf("%s: markdown:\n%s", name, md)
		}
		// the stopped size is not in the fit: two ok sizes
		for _, g := range rep.Growth {
			if g.Sizes != 2 {
				t.Errorf("%s: growth over %d sizes", name, g.Sizes)
			}
		}
	}
	// what rivus was given
	rep, _, _ := runFakeLadder(t, "mem=20", "x1,x2")
	if rep.StopMemory != "6GiB" || rep.TimeoutSecs != 60 {
		t.Errorf("limits not in the report: %+v", rep)
	}
}

// A size that fails (not a limit) ends the ladder with exit code 2 and still leaves the report.
func TestLadderFailureIsNotALimit(t *testing.T) {
	rep, code, md := runFakeLadder(t, "fail=20", "x1,x2,x4")
	if code != 2 || !rep.Failed || rep.Stages[len(rep.Stages)-1].Status != StageFailed {
		t.Fatalf("code %d, %+v", code, rep)
	}
	if len(rep.Stages) != 2 || !strings.Contains(md, "FAILED") || !strings.Contains(md, "boom") {
		t.Errorf("stages %d, markdown:\n%s", len(rep.Stages), md)
	}
}

// The text of rivus goes to the job summary and the log: its control characters are removed where it comes in.
func TestLadderReasonHasNoControlCharacters(t *testing.T) {
	rep, _, md := runFakeLadder(t, "fail=20", "x1,x2")
	reason := rep.Stages[len(rep.Stages)-1].Reason
	for _, text := range []string{reason, md} {
		for _, r := range text {
			if r != '\n' && r != '\t' && unicode.IsControl(r) {
				t.Fatalf("control character %q in %q", r, text)
			}
		}
	}
	if !strings.Contains(reason, "boom") {
		t.Errorf("reason %q", reason)
	}
}

// A runner that dies takes scalecmp with it: what is left is the log and, on a machine that survives, the files written after each size.
// The test runs the ladder in a process of its own, which the fake rivus kills at the second size.
func TestLadderKilledKeepsTheSizesBefore(t *testing.T) {
	if dir := os.Getenv("LADDER_CHILD_DIR"); dir != "" {
		buildToolsFn = func(context.Context, string, string, string, []Shape) (*tools, error) {
			return &tools{goscalegen: filepath.Join(dir, "goscalegen")}, nil
		}
		_, _ = runLadder(context.Background(), ".", filepath.Join(dir, "rivus"), filepath.Join(dir, "c.json"), "scc", "", "x1,x2,x4", time.Minute, "",
			filepath.Join(dir, "ladder.json"), filepath.Join(dir, "ladder.md"), io.Discard)
		t.Fatal("the ladder was not killed")
	}
	dir := t.TempDir()
	for name, body := range map[string]string{
		"rivus":      strings.Replace(fakeRivus, "if at kill;", "if at die; then kill -9 $PPID; exit 0; fi\nif at kill;", 1),
		"goscalegen": fakeGen,
		"c.json":     `{"defaults":{"steps":3,"gate":["adds_total"],"max_ratio":2.5},"shapes":[{"name":"scc","gen_shapes":"scc","param":"ring","base":10}]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLadderKilledKeepsTheSizesBefore$")
	// the killed child cannot remove its work directory: it goes under dir
	cmd.Env = append(os.Environ(), "LADDER_CHILD_DIR="+dir, "LADDER_FAKE=die=20", "TMPDIR="+dir)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err == nil || !strings.Contains(err.Error(), "killed") {
		t.Fatalf("the child was not killed: %v\n%s", err, errb.String())
	}
	for _, want := range []string{"ring=10 (1 of 3): starting", "| 10 | ok | 100 |", "ring=20 (2 of 3): starting"} {
		if !strings.Contains(errb.String(), want) {
			t.Errorf("standard error has no %q:\n%s", want, errb.String())
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "ladder.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep LadderReport
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Done || len(rep.Stages) != 1 || rep.Stages[0].N != 10 || rep.Stages[0].Work["summary_elems"] != 100 {
		t.Errorf("json: %+v", rep)
	}
	md, err := os.ReadFile(filepath.Join(dir, "ladder.md"))
	if err != nil || !strings.Contains(string(md), "| 10 | ok |") || !strings.Contains(string(md), "Not finished") {
		t.Errorf("markdown: %v\n%s", err, md)
	}
}

func TestLadderNeedsOneShape(t *testing.T) {
	cfg := writeConfig(t, `{"defaults":{"steps":3,"gate":["adds_total"],"max_ratio":2.5},"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10},{"name":"b","gen_shapes":"scc","param":"ring","base":10}]}`)
	var md bytes.Buffer
	if code, err := runLadder(context.Background(), ".", "rivus", cfg, "", "", "x1,x2", 0, "", "", "", &md); err == nil || code != 2 {
		t.Errorf("two shapes: code %d, err %v", code, err)
	}
}
