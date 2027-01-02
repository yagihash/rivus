package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/testutil"
)

// The analysis runs the components of a level at the same time. The order in which they
// finish must not reach the output: the same input gives the same bytes,
// whatever GOMAXPROCS and -workers are. A write that goes into the shared state in the order
// of the goroutines (pendingGlobals before commitGlobals sorted it) shows here as a path
// that starts in a different writer, and a different fingerprint["path@1"] (which `rivus
// resolve` reads as "the path changed").
//
// What does not need to be the same is the time: duration_ms, dep_spent_ms, own_spent_ms, and the memory the run used
// (summary.memory_peak_bytes, memory_limit_exceeded, gc_cpu_fraction, live_heap_max_bytes, memory_phases).

// stable returns the report without the fields that are a clock.
func stable(t *testing.T, out []byte) []byte {
	t.Helper()
	var rep map[string]any
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if st, ok := rep["stats"].(map[string]any); ok {
		for _, k := range clockKeys {
			delete(st, k)
		}
		dropClocks(st["extract"]) // extract[].stage_ms
		// slowest_funcs (-pass-stats) is a list of the slowest functions by the clock
		delete(st, "slowest_funcs")
		// packages_top (-pass-stats) has the time each package took: a clock too
		if pk, ok := st["packages_top"].([]any); ok {
			for _, row := range pk {
				if m, ok := row.(map[string]any); ok {
					delete(m, "spent_ms")
				}
			}
		}
	}
	// what this run did with the memory: the peak and the share of the collector move with the load, like a clock
	if sm, ok := rep["summary"].(map[string]any); ok {
		for _, k := range machineSummaryKeys {
			delete(sm, k)
		}
	}
	b, err := json.Marshal(rep) // sorted keys
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// analyzeWith runs `rivus analyze args...` in dir with GOMAXPROCS=procs ("": the default). The input is one that
// converges: exit code 4 (the analysis is not complete) fails the test. Before the exit code existed a run
// that did not converge was 0, and a test that accepts 4 would pass when every run stops by the pass limit (the runs
// are the same as each other, so a determinism test does not see it).
func analyzeWith(t *testing.T, dir, procs string, args ...string) []byte {
	t.Helper()
	return analyzeRun(t, dir, procs, false, args...)
}

// analyzeMayStop is analyzeWith for a run that may stop before it is complete: the clock (-timeout on a loaded machine,
// TestSelfAnalysisConverges, which checks stats.converged itself) or a pass limit that is the point of the input.
func analyzeMayStop(t *testing.T, dir, procs string, args ...string) []byte {
	t.Helper()
	return analyzeRun(t, dir, procs, true, args...)
}

func analyzeRun(t *testing.T, dir, procs string, mayStop bool, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze"}, heavyLimits(args...)...)...)
	cmd.Dir = dir
	cmd.Stdin = noInput()
	cmd.Env = os.Environ()
	if procs != "" {
		cmd.Env = append(cmd.Env, "GOMAXPROCS="+procs)
	}
	out, err := cmd.Output()
	if err = notFailedIf(err, mayStop); err != nil {
		var stderr []byte
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = ee.Stderr
		}
		t.Fatalf("analyze %v: %v\n%s", args, err, stderr)
	}
	return stable(t, out)
}

// sameEveryTime analyses the same input `runs` times under each GOMAXPROCS (1, 4, the
// default) and -workers (the default, 1, 2, 16), and fails when two outputs differ.
func sameEveryTime(t *testing.T, dir string, runs int, args ...string) {
	t.Helper()
	var first []byte
	var firstHow string
	for _, procs := range []string{"1", "4", ""} {
		for _, workers := range []string{"", "1", "2", "16"} {
			for i := 0; i < runs; i++ {
				a := args
				if workers != "" {
					a = append([]string{"-workers", workers}, args...)
				}
				got := analyzeWith(t, dir, procs, a...)
				how := fmt.Sprintf("GOMAXPROCS=%q -workers=%q run %d", procs, workers, i)
				if first == nil {
					first, firstHow = got, how
					continue
				}
				if !bytes.Equal(first, got) {
					t.Fatalf("the output differs: %s and %s\n%s", firstHow, how, firstDifference(first, got))
				}
			}
		}
	}
}

// firstDifference describes where the findings of two reports differ.
func firstDifference(a, b []byte) string {
	var ra, rb report.Report
	if json.Unmarshal(a, &ra) != nil || json.Unmarshal(b, &rb) != nil {
		return "(not a report)"
	}
	if len(ra.Findings) != len(rb.Findings) {
		return fmt.Sprintf("findings: %d and %d", len(ra.Findings), len(rb.Findings))
	}
	for i := range ra.Findings {
		pa, pb := ra.Findings[i].Fingerprint["path@1"], rb.Findings[i].Fingerprint["path@1"]
		if pa != pb {
			return fmt.Sprintf("finding %s: path %s and %s\n  %s\n  %s", ra.Findings[i].ID, pa, pb, stepFuncs(ra.Findings[i].Paths[0].StepList()), stepFuncs(rb.Findings[i].Paths[0].StepList()))
		}
	}
	// not in the paths of the findings: say what else differs (the stats, the uncertainties ...), the first few places
	var ga, gb any
	if json.Unmarshal(a, &ga) == nil && json.Unmarshal(b, &gb) == nil {
		var diffs []string
		jsonDiff("", ga, gb, &diffs)
		if len(diffs) > 0 {
			if len(diffs) > 8 {
				diffs = append(diffs[:8], "...")
			}
			return "differs elsewhere:\n  " + strings.Join(diffs, "\n  ")
		}
	}
	return "(not in the findings' paths)"
}

// jsonDiff lists where two decoded JSON values differ (a path and the two values, cut short).
func jsonDiff(path string, a, b any, out *[]string) {
	if len(*out) > 8 {
		return
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			*out = append(*out, path+": an object and something else")
			return
		}
		keys := map[string]bool{}
		for k := range x {
			keys[k] = true
		}
		for k := range y {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			xv, xok := x[k]
			yv, yok := y[k]
			switch {
			case !xok:
				*out = append(*out, fmt.Sprintf("%s/%s: only in the second", path, k))
			case !yok:
				*out = append(*out, fmt.Sprintf("%s/%s: only in the first", path, k))
			default:
				jsonDiff(path+"/"+k, xv, yv, out)
			}
		}
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			*out = append(*out, fmt.Sprintf("%s: lists of %d and %d", path, len(x), lenOf(b)))
			return
		}
		for i := range x {
			jsonDiff(fmt.Sprintf("%s[%d]", path, i), x[i], y[i], out)
		}
	default:
		if fmt.Sprint(a) != fmt.Sprint(b) {
			sa, sb := fmt.Sprint(a), fmt.Sprint(b)
			if len(sa) > 60 {
				sa = sa[:60] + "..."
			}
			if len(sb) > 60 {
				sb = sb[:60] + "..."
			}
			*out = append(*out, fmt.Sprintf("%s: %s and %s", path, sa, sb))
		}
	}
}

func lenOf(v any) int {
	if l, ok := v.([]any); ok {
		return len(l)
	}
	return -1
}

func stepFuncs(steps []taint.Step) string {
	var s []string
	for _, st := range steps {
		s = append(s, st.Func[strings.LastIndex(st.Func, ".")+1:])
	}
	return strings.Join(s, " ")
}

// TestDeterministicLargeSCC: testdata/scc has a strongly connected component of 8 functions or more, which is
// gone through round by round (engine_schedule.go: parallelSCC), each function against the summaries the last round left,
// whatever -workers is. The other inputs of these tests have no such component. With -workers 1 it used to be gone
// through one function at a time, so the representative paths and the stats differed (R-43). The whole
// output (findings, uncertainties, stats) is the same for -workers 1, 2, 16 and the default.
func TestDeterministicLargeSCC(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "scc")
	var first []byte
	var firstW string
	for _, w := range []string{"1", "2", "16", ""} {
		args := []string{"-rules", "rules.yaml", "./..."}
		if w != "" {
			args = append([]string{"-workers", w}, args...)
		}
		got := analyzeWith(t, dir, "", args...)
		if first == nil {
			first, firstW = got, w
		} else if !bytes.Equal(first, got) {
			t.Fatalf("-workers %q and -workers %q differ\n%s", firstW, w, firstDifference(first, got))
		}
	}
}

// TestDeterministicGlobalWriters: the writers of gwriters are in the same level, and the
// path of the finding starts in the first of them: always the same one.
func TestDeterministicGlobalWriters(t *testing.T) {
	t.Parallel()
	sameEveryTime(t, testutil.Testdata(), 2, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/paramshare/gwriters")
}

// TestDeterministicParamshare: the four global cases of paramshare.
func TestDeterministicParamshare(t *testing.T) {
	if testing.Short() {
		t.Skip("many runs of the analysis of every case: run on main and in the weekly CI (a pull request runs -short)")
	}
	for _, p := range []string{"globalw", "gwrite", "gwritehelper", "gqueue"} {
		t.Run(p, func(t *testing.T) {
			sameEveryTime(t, testutil.Testdata(), 2, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/paramshare/"+p)
		})
	}
}

// TestDeterministicCuratedGo: testdata/go-curated, with -sites and -pass-stats together. stable() compares the
// whole report, so one comparison covers both the findings and sites and the -pass-stats diagnostics
// (pass_changes, unmodeled_top, ... in `stats`; only the clocks are hidden). It replaces two tests that
// analysed the same input with one of the flags each.
func TestDeterministicCuratedGo(t *testing.T) {
	if testing.Short() {
		t.Skip("many runs of the analysis of testdata/go-curated with -sites -pass-stats: run on main and in the weekly CI (a pull request runs -short)")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-curated"))
	if err != nil {
		t.Fatal(err)
	}
	sameEveryTime(t, dir, 2, "-sites", "-pass-stats", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
}

// TestDeterministicCuratedDart needs RIVUS_DART, TestDeterministicCuratedRust RIVUS_RUST.
func TestDeterministicCuratedDart(t *testing.T) {
	t.Parallel()
	stream, dir := dartCuratedStream(t)
	sameEveryTimeIR(t, dir, stream)
}

func TestDeterministicCuratedRust(t *testing.T) {
	t.Parallel()
	stream, dir := rustCuratedStream(t)
	sameEveryTimeIR(t, dir, stream)
}

func sameEveryTimeIR(t *testing.T, dir string, stream []byte) {
	t.Helper()
	irFile := filepath.Join(t.TempDir(), "curated.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(dir, "rules.yaml")
	args := append([]string{"-pass-stats", "-sites", "-ir", irFile, "-rules", rules}, pairFlags("", rules)...)
	sameEveryTime(t, dir, 2, args...)
}

// selfGuardTimeout stops a self-analysis that does not end. It judges nothing about speed: the seconds move with the
// machine and with the tests that run beside this one, so the work (adds_total) is what scripts/ci/self-check.sh judges.
// It is shorter than the -timeout of go test (30m), so that a stopped run still says its stats.
const selfGuardTimeout = "20m"

// TestSelfAnalysisConverges: rivus analysed by rivus ends and converges.
// A run that goes wrong does not go a little over: it does not finish at all, so one run catches it. The
// determinism of the engine is seen on small inputs (testdata/scc through TestDeterministicLargeSCC, which compares
// the whole output under -workers 1, 2, 16 and the default); this test used to run rivus three times under
// other GOMAXPROCS and compare the findings only.
//
// The bodies of the dependencies are read one level deep only (-dep-depth 1): with every body the
// run never finished. When the run does not finish, the stats that tell how big the
// summaries grew are logged.
func TestSelfAnalysisConverges(t *testing.T) {
	// A pull request runs with -short and skips this, unless its CI asks for it (RIVUS_SELF_ANALYSIS=1: the change touches what moves the amount of summary).
	if testing.Short() && os.Getenv("RIVUS_SELF_ANALYSIS") == "" {
		t.Skip("rivus analysed by rivus: run on main, in the weekly CI and in the CI of a pull request that moves the amount of summary (RIVUS_SELF_ANALYSIS=1)")
	}
	// beside the stats, what each function adds to them: self-check.sh lists the functions that grew
	stats := os.Getenv("RIVUS_SELF_STATS_OUT")
	if stats != "" {
		if err := os.MkdirAll(filepath.Dir(stats), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv(funcSizesEnv, filepath.Join(filepath.Dir(stats), "self-funcs.json"))
	}
	start := time.Now()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	out := analyzeMayStop(t, root, "", "-rules", "testdata/dogfood/rules.yaml", "-dep-depth", "1", "-timeout", selfGuardTimeout, "./...")
	var rep struct {
		Stats         map[string]any       `json:"stats"`
		Uncertainties []*taint.Uncertainty `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	converged, _ := rep.Stats["converged"].(bool)
	timedOut, _ := rep.Stats["timed_out"].(bool)
	if !converged || timedOut {
		why := "the run did not converge"
		if timedOut {
			why = "the run did not finish (stopped by the guard clock, -timeout " + selfGuardTimeout + ")"
		}
		t.Errorf("%s (converged=%v timed_out=%v)\n%s", why, converged, timedOut, showStats(rep.Stats))
		return
	}
	// functions is logged so that summary_elems per function (the work for each function, apart from the amount of code) can be compared
	t.Logf("finished: passes=%v summary_elems=%v functions=%v", rep.Stats["passes"], rep.Stats["summary_elems"], rep.Stats["functions"])
	// RIVUS_SELF_STATS_OUT: where CI takes the numbers from (scripts/ci/self-check.sh reads this file; main keeps it as an artifact for the pull requests' base)
	if path := stats; path != "" {
		// the functions that the work limit cut: all of them (summary.functions_cut lists only the first ten)
		var cut []string
		for _, c := range report.CutFunctionsOf(rep.Uncertainties) {
			if c.Limit == "budget" {
				cut = append(cut, c.Func)
			}
		}
		kinds := map[string]int{}
		for _, u := range rep.Uncertainties {
			kinds[u.Kind]++
		}
		b, err := json.Marshal(map[string]any{
			"summary_elems": rep.Stats["summary_elems"], "summary_sink_reaches": rep.Stats["summary_sink_reaches"], "functions": rep.Stats["functions"],
			// the largest function of each of the two sizes: a limit per function is an average, which one function hardly moves
			"largest_summary": rep.Stats["largest_summary"], "largest_summary_elems": rep.Stats["largest_summary_elems"],
			"largest_sink_summary": rep.Stats["largest_sink_summary"], "largest_summary_sink_reaches": rep.Stats["largest_summary_sink_reaches"],
			"passes": rep.Stats["passes"], "seconds": time.Since(start).Seconds(),
			// not 0: the clock cut a function, and the numbers depend on the load of the machine
			"func_timeouts": rep.Stats["func_timeouts"],
			// the work limit: the run sets no other than the default
			"budget":           taint.DefaultOptions().Budget,
			"budget_exhausted": rep.Stats["budget_exhausted"], "budget_funcs": cut,
			"adds_max_single_run": rep.Stats["adds_max_single_run"],
			// the work of the whole run: the largest single analysis can fall while the total rises
			"adds_total": rep.Stats["adds_total"], "reanalyses": rep.Stats["reanalyses"], "cell_paths_total": rep.Stats["cell_paths_total"],
			// the entries of the report's uncertainties, in all and of each kind
			"uncertainties": len(rep.Uncertainties), "uncertainty_kinds": kinds,
		})
		if err == nil {
			err = os.WriteFile(path, append(b, '\n'), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// statsShown lists the stats fields shown when the self-analysis does not converge, with what an
// absent one means. Two kinds: the omitempty fields (largest_summary, largest_summary_elems,
// largest_sink_summary, largest_summary_sink_reaches, out_widened_outputs) are absent when zero (a number) or empty (a string; largest_summary and
// largest_sink_summary are the names of functions, so absent is "" and not 0); the others (passes, summary_elems,
// summary_sink_reaches, summary_steps, budget_exhausted) are not omitempty, so absent is not expected and says so.
var statsShown = []struct{ key, absent string }{
	{"passes", "(absent: not omitempty, the output lacks it)"},
	{"summary_elems", "(absent: not omitempty, the output lacks it)"},
	{"summary_sink_reaches", "(absent: not omitempty, the output lacks it)"},
	{"largest_summary", `"" (no output: omitted when empty)`},
	{"largest_summary_elems", "0 (no output: omitted when zero)"},
	{"largest_sink_summary", `"" (no output: omitted when empty)`},
	{"largest_summary_sink_reaches", "0 (no output: omitted when zero)"},
	{"summary_steps", "(absent: not omitempty, the output lacks it)"},
	{"out_widened_outputs", "0 (no output: omitted when zero)"},
	{"budget_exhausted", "(absent: not omitempty, the output lacks it)"},
}

func showStats(stats map[string]any) string {
	var lines []string
	for _, f := range statsShown {
		v, ok := stats[f.key]
		if !ok {
			v = f.absent
		}
		lines = append(lines, fmt.Sprintf("%s=%v", f.key, v))
	}
	return strings.Join(lines, "\n")
}

// TestPassStatsChangeNothing: with -pass-stats the report has the new fields, and nothing else
// differs from the report without it.
func TestPassStatsChangeNothing(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "go-curated"))
	if err != nil {
		t.Fatal(err)
	}
	var plain, with map[string]any
	if err := json.Unmarshal(stable(t, analyzeWith(t, dir, "", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")), &plain); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stable(t, analyzeWith(t, dir, "", "-pass-stats", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")), &with); err != nil {
		t.Fatal(err)
	}
	st := with["stats"].(map[string]any)
	for _, k := range []string{"unmodeled_top", "packages_top", "largest_scc_packages", "summary_sizes", "dispatch_candidates", "pass_sizes"} {
		if _, ok := st[k]; !ok {
			t.Errorf("no %s in stats: %v", k, st)
		}
	}
	delete(st, "pass_changes") // there are none when the run settles in one pass
	sizes, _ := st["pass_sizes"].([]any)
	if len(sizes) == 0 {
		t.Fatalf("no pass_sizes in stats: %v", st)
	}
	last, _ := sizes[len(sizes)-1].(map[string]any)
	if n, _ := last["result"].(float64); n == 0 {
		t.Errorf("pass_sizes counts no result element at the end of the run: %v", last)
	}
	// the sizes at the end of the last pass are the summaries the run ends with: every element is of one of the four kinds of output
	var atEnd float64
	for _, k := range []string{"global", "param", "result", "throw"} {
		n, ok := last[k].(float64)
		if !ok {
			t.Errorf("no %s in the last row of pass_sizes: %v", k, last)
		}
		atEnd += n
	}
	if total, _ := st["summary_elems"].(float64); atEnd != total {
		t.Errorf("the last row of pass_sizes holds %v elements, the summaries %v: %v", atEnd, total, last)
	}
	if sum := func() (n float64) {
		for _, s := range sizes {
			m, _ := s.(map[string]any)
			v, _ := m["mapped_elems"].(float64)
			n += v
		}
		return
	}(); sum == 0 {
		t.Errorf("pass_sizes counts no element carried into a caller: %v", sizes)
	}
	delete(st, "pass_sizes") // counts of the work: the passes' sizes
	delete(st, "unmodeled_top")
	delete(st, "packages_top")
	delete(st, "slowest_funcs")
	delete(st, "largest_scc_packages")
	delete(st, "summary_sizes")
	delete(st, "dispatch_candidates")
	delete(st, "flat_outputs")
	// the hops of a path that did not keep the shape of a record are marked, with -pass-stats only
	fs, _ := with["findings"].([]any)
	for _, f := range fs {
		fm := f.(map[string]any)
		delete(fm, "flat_causes")
		ps, _ := fm["paths"].([]any)
		for _, p := range ps {
			steps, _ := p.(map[string]any)["steps"].([]any)
			for _, s := range steps {
				delete(s.(map[string]any), "flat")
			}
		}
	}
	// the notes of the findings by symbol are in the summary, with -pass-stats only
	if sm, ok := with["summary"].(map[string]any); ok {
		delete(sm, "on_findings_top")
		delete(sm, "on_findings_dispatch_candidates")
	}
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(with)
	if !bytes.Equal(a, b) {
		t.Fatalf("-pass-stats changed the report\n%s", firstDifference(a, b))
	}
}

// A run that is narrowed to one command also lists the sites of the other packages of the module: the output is
// the same every time, whatever -workers and GOMAXPROCS are.
func TestNarrowedRunIsTheSameEveryTime(t *testing.T) {
	t.Parallel()
	sameEveryTime(t, writeProjectModule(t), 2, "./cmd/...")
}

// TestDeterministicWideLevel: the whole of testdata/go (about 2,000 functions) is analysed twice with the
// default -workers, and the whole output is compared. The other inputs of these tests have few functions in the
// same level (testdata/scc 2, go-curated 26); here the widest level has about a thousand, so the components
// of a level that run at the same time are many, and an order of finishing that reaches the output shows here.
// The two runs above run on pull requests too (no -short): one run is about 3 seconds. Without -short, the
// output with -workers 1 and with -workers 16 is also compared with the first one: a different degree of
// parallelism changes the order of work, and an order that reaches the output shows here.
func TestDeterministicWideLevel(t *testing.T) {
	t.Parallel()
	args := []string{"-pass-stats", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."}
	first := analyzeWith(t, testutil.Testdata(), "", args...)
	var rep struct {
		Stats struct {
			WidestLevel int `json:"widest_level"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(first, &rep); err != nil {
		t.Fatal(err)
	}
	// the point of the input: if it stops being wide, this test no longer tests what it says
	if rep.Stats.WidestLevel < 300 {
		t.Fatalf("widest_level is %d: testdata/go is no longer a wide input (the test needs 300 or more)", rep.Stats.WidestLevel)
	}
	second := analyzeWith(t, testutil.Testdata(), "", args...)
	if !bytes.Equal(first, second) {
		t.Fatalf("two runs differ\n%s", firstDifference(first, second))
	}
	if testing.Short() {
		return
	}
	for _, w := range []string{"1", "16"} {
		got := analyzeWith(t, testutil.Testdata(), "", append([]string{"-workers", w}, args...)...)
		if !bytes.Equal(first, got) {
			t.Fatalf("-workers %s differs from the default workers\n%s", w, firstDifference(first, got))
		}
	}
}
