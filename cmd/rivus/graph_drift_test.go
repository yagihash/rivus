package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/extractorhash"
	"github.com/yagihash/rivus/internal/graphcheck"
)

// The drift between "rivus index" and "rivus analyze -db": the three invariants of internal/graphcheck, counted on the
// fixtures of testdata. The counts are recorded in scripts/bench/drift/testdata.json and may not grow (the goal is
// that every one of them is 0: write the lower count there when a change makes it fall). The same check over rivus-bench is
// `benchcmp drift`.

const driftBaseline = "../../scripts/bench/drift/testdata.json"

func driftRecorded(t *testing.T) map[string]graphcheck.Counts {
	t.Helper()
	b, err := os.ReadFile(driftBaseline)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]graphcheck.Counts
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func driftAbs(t *testing.T, parts ...string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join(append([]string{"..", ".."}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// driftGo checks a Go module of testdata.
func driftGo(t *testing.T, dir string, args ...string) *graphcheck.Result {
	t.Helper()
	res, err := graphcheck.Run(binary, dir, append([]string{"-lang", "go"}, args...), nil)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// driftDartPub: case dir -> *driftPub. The result of `pub get` is kept with its Once, so a call that did not run it sees the failure of the one that did.
var driftDartPub sync.Map

type driftPub struct {
	once sync.Once
	err  error
}

// driftDart checks a Dart case of testdata/dart/cases (its rules.yaml, when it has one).
func driftDart(t *testing.T, name string) *graphcheck.Result {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir := driftAbs(t, "testdata", "dart", "cases", name)
	words := strings.Fields(dart)
	pub, _ := driftDartPub.LoadOrStore(dir, new(driftPub))
	p := pub.(*driftPub)
	p.once.Do(func() {
		if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
			get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
			get.Dir = dir
			if out, err := get.CombinedOutput(); err != nil {
				p.err = fmt.Errorf("pub get: %v\n%s", err, out)
			}
		}
	})
	if p.err != nil {
		t.Fatal(p.err)
	}
	args := []string{"-lang", "dart"}
	if _, err := os.Stat(filepath.Join(dir, "rules.yaml")); err == nil {
		args = append(args, "-rules", "rules.yaml")
		args = append(args, pairFlags(dir, "rules.yaml")...)
	}
	env := driftDartEnv(t, dart)
	res, err := graphcheck.RunExtractOnce(binary, dir, append(args, "./..."), env)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// The check that extracts once (the IR of the first run is read by the other two) finds what the check that extracts three times finds: the same
// violations, the same hops and the same call sites.
func TestDriftExtractOnceIsTheSameCheck(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"drift_fields", "drift_closures", "callgraph_values", "synclisten"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			once := driftDart(t, name)
			dir := driftAbs(t, "testdata", "dart", "cases", name)
			args := []string{"-lang", "dart"}
			if _, err := os.Stat(filepath.Join(dir, "rules.yaml")); err == nil {
				args = append(args, "-rules", "rules.yaml")
				args = append(args, pairFlags(dir, "rules.yaml")...)
			}
			env := driftDartEnv(t, os.Getenv("RIVUS_DART"))
			three, err := graphcheck.Run(binary, dir, append(args, "./..."), env)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(once.Violations, three.Violations) || once.Hops != three.Hops || once.Calls != three.Calls || !reflect.DeepEqual(once.Notes, three.Notes) {
				t.Errorf("extracting once: %+v\nthree times: %+v", once, three)
			}
		})
	}
}

// driftDartEnv names the Dart extractor: the executable of RIVUS_DART_EXTRACTOR when it is set, else the source run by dart. A named executable must say
// that it was built from this source, or the tests would judge another extractor than the one of the tree.
func driftDartEnv(t *testing.T, dart string) []string {
	t.Helper()
	if e := os.Getenv("RIVUS_DART_EXTRACTOR"); e != "" {
		driftExtractorOnce.Do(func() { driftExtractorErr = driftCheckExtractor(e, driftAbs(t, "extractor", "dart")) })
		if driftExtractorErr != nil {
			t.Fatal(driftExtractorErr)
		}
		return []string{"RIVUS_DART_EXTRACTOR=" + e}
	}
	return []string{"RIVUS_DART_EXTRACTOR=" + dart + " run " + filepath.Join(driftAbs(t, "extractor", "dart"), "bin", "rivus_dart.dart")}
}

var (
	driftExtractorOnce sync.Once
	driftExtractorErr  error
)

// driftCheckExtractor asks the extractor command which source it was built from (`--version`, as rivus does) and compares it with the source at src.
func driftCheckExtractor(command, src string) error {
	want, err := extractorhash.Compute("dart", src)
	if err != nil {
		return err
	}
	words := strings.Fields(command)
	out, err := exec.Command(words[0], append(words[1:], "--version")...).Output()
	if err != nil {
		return fmt.Errorf("RIVUS_DART_EXTRACTOR=%s: --version: %w", command, err)
	}
	if !slices.Contains(strings.Fields(string(out)), "source="+want) {
		return fmt.Errorf("RIVUS_DART_EXTRACTOR=%s was not built from the source of this tree (it answers %q, the source is %s): build it again, or unset it", command, strings.TrimSpace(string(out)), want)
	}
	return nil
}

// driftWant checks the counts of one fixed case: exactly these, per invariant (0 where it is not named).
func driftWant(t *testing.T, res *graphcheck.Result, want map[string]int) {
	t.Helper()
	got := graphcheck.Count(res.Violations)
	for _, inv := range []string{graphcheck.SameCalls, graphcheck.HopIsEdge, graphcheck.TracedInCalls, graphcheck.FlowSameCalls, graphcheck.StructureInFlow} {
		if got[inv] != want[inv] {
			t.Errorf("%s: %d violations, want %d", inv, got[inv], want[inv])
		}
	}
	if t.Failed() {
		for _, v := range res.Violations {
			t.Logf("%s/%s: %s", v.Invariant, v.Shape, v.Detail)
		}
	}
}

// Function values held in fields, a top-level variable and lists: the index says it did not follow their calls (that is not a
// violation) and the analysis resolves them; the calls that the analysis followed in a closure are edges of the graph (kind
// context).
func TestDriftDartFields(t *testing.T) {
	t.Parallel()
	driftWant(t, driftDart(t, "drift_fields"), nil)
}

// A closure called with a function value that the caller gives it: the path of the finding goes through that call, and the
// graph has the edge (kind context). The source (the `Request` of package:shelf) and the sinks (`File.writeAsStringSync`) are
// built-in rows: the case has no rules of its own.
func TestDriftDartClosures(t *testing.T) {
	t.Parallel()
	driftWant(t, driftDart(t, "drift_closures"), nil)
}

// http.HandlerFunc(h9) called through http.Handler: the graph reaches (net/http.HandlerFunc).ServeHTTP and stops (h9 is only
// a reference), and the analysis does not carry a value from case9 into h9 through it, while the same flow through a direct
// call is found. The first is recorded here as it is (a miss that the graph shows as a stop, not a violation of the
// invariants: no hop of a path is missing an edge, because no path goes through ServeHTTP).
func TestDriftGoHandlerFunc(t *testing.T) {
	t.Parallel()
	dir := driftAbs(t, "testdata", "go-drift")
	driftWant(t, driftGo(t, dir, "-rules", "rules.yaml", "./handlerfunc"), nil)
	var doc struct {
		Findings []struct {
			Source struct{ Symbol string }
			Paths  []struct{ Steps []struct{ Func string } }
		}
	}
	if err := json.Unmarshal(runIn(t, binary, dir, nil, "analyze", "-lang", "go", "-rules", "rules.yaml", "./handlerfunc"), &doc); err != nil {
		t.Fatal(err)
	}
	var viaDirect, viaServeHTTP int
	for _, f := range doc.Findings {
		if f.Source.Symbol != "os.Getenv" {
			continue
		}
		for _, p := range f.Paths {
			switch first := p.Steps[0].Func; {
			case strings.HasSuffix(first, ".caseDirect"):
				viaDirect++
			case strings.HasSuffix(first, ".case9"):
				viaServeHTTP++
			}
		}
	}
	if viaDirect != 1 {
		t.Errorf("%d findings from caseDirect, want 1", viaDirect)
	}
	// 0 today: the flow stops at (net/http.HandlerFunc).ServeHTTP. When it is followed this is 1: change it, and lower the counts.
	if viaServeHTTP != 0 {
		t.Errorf("%d findings from case9: the flow through HandlerFunc.ServeHTTP is followed now, so record that here", viaServeHTTP)
	}
}

// The ratchet: the counts over the fixtures of testdata may not be above the recorded ones.
func TestDriftRatchetGo(t *testing.T) {
	t.Parallel()
	total := graphcheck.Counts{}
	for _, c := range []struct {
		dir  string
		args []string
	}{
		{driftAbs(t, "testdata", "go"), []string{"-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/..."}},
		{driftAbs(t, "testdata", "go-drift"), []string{"-rules", "rules.yaml", "./..."}},
	} {
		total.Add(graphcheck.Count(driftGo(t, c.dir, c.args...).Violations))
	}
	driftRatchet(t, "go", total)
}

func TestDriftRatchetDart(t *testing.T) {
	t.Parallel()
	if os.Getenv("RIVUS_DART") == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	cases, err := filepath.Glob(driftAbs(t, "testdata", "dart", "cases", "*", "pubspec.yaml"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no Dart case: %v", err)
	}
	sort.Strings(cases)
	var mu sync.Mutex
	total := graphcheck.Counts{}
	t.Run("cases", func(t *testing.T) {
		for _, p := range cases {
			name := filepath.Base(filepath.Dir(p))
			t.Run(name, func(t *testing.T) {
				if name == "callson" {
					t.Skip("a calls row of a model file has no key yet for on and self_strip_suffix (testdata/dart/cases/callson/rules.yaml)")
				}
				t.Parallel()
				c := graphcheck.Count(driftDart(t, name).Violations)
				mu.Lock()
				total.Add(c)
				mu.Unlock()
			})
		}
	})
	driftRatchet(t, "dart", total)
}

func driftRatchet(t *testing.T, lang string, got graphcheck.Counts) {
	t.Helper()
	up, down := got.Exceeds(driftRecorded(t)[lang])
	for _, s := range up {
		t.Errorf("drift %s %s: more violations than recorded. The index and analyze -db must not drift further apart", lang, s)
	}
	for _, s := range down {
		t.Logf("drift %s %s: fewer than recorded: lower it in %s", lang, s, driftBaseline)
	}
}
