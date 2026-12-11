package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// testdata/dart/cases/dyncall holds the calls of Dart that name no function: `d.m(x)` on a `dynamic`, `f(x)` of a function value held
// in a `dynamic`, and `Function.apply(f, [x])`. The test pins today's result, so that a fix shows as a failure to turn into the
// right name: a function whose name ends in F has a flow that is found, C has none, MissF is a flow that is not found (a known
// miss) and FpC has no flow but is reported (a known false positive). It also pins what the IR and the call graph say about the
// three calls, which is where the misses come from.
func TestDartDynamicCalls(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "dyncall"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "lib.dart"))
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^void (\w+)\(`).FindAllStringSubmatch(string(src), -1)
	if len(names) < 14 {
		t.Fatalf("the case functions were not found: %d", len(names))
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	if built := os.Getenv("RIVUS_DART_EXTRACTOR"); built != "" {
		// a built extractor (the one rivus finds itself) where `dart run` cannot write the pub cache
		cmd = exec.Command(built, dir)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	tmp := t.TempDir()
	irFile := filepath.Join(tmp, "dyncall.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(dir, "rules.yaml")

	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", rules}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		kinds := map[string]map[string]bool{} // the kinds of uncertainty of the finding of each case
		for _, f := range rep.Findings {
			// the case is the function that holds the source (the sink is in the callee, or in the case itself)
			n := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
			seen[n] = true
			if kinds[n] == nil {
				kinds[n] = map[string]bool{}
			}
			for _, u := range f.Uncertainties {
				kinds[n][u.Kind] = true
			}
		}
		for _, m := range names {
			n := m[1]
			switch {
			case strings.HasSuffix(n, "MissF"):
				if seen[n] {
					t.Errorf("%v: %s: found now: rename it to ...F", flags, n)
				}
			case strings.HasSuffix(n, "FpC"):
				if !seen[n] {
					t.Errorf("%v: %s: no finding now: rename it to ...C", flags, n)
				}
			case strings.HasSuffix(n, "F"):
				if !seen[n] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
				}
			case strings.HasSuffix(n, "C"):
				if seen[n] {
					t.Errorf("%v: %s: a finding where nothing flows", flags, n)
				}
			}
			// only Function.apply says it does not know: the function it is given is assumed to be called (assumed_call, when the sink is
			// in it), or what goes in is what comes out (unmodeled_library_call, when the sink reads the result); the other calls say nothing
			if seen[n] {
				apply, ret := strings.HasPrefix(n, "apply"), strings.Contains(n, "Ret")
				if got, want := kinds[n]["assumed_call"], apply && !ret; got != want {
					t.Errorf("%v: %s: assumed_call = %v, want %v", flags, n, got, want)
				}
				if got, want := kinds[n]["unmodeled_library_call"], apply && ret; got != want {
					t.Errorf("%v: %s: unmodeled_library_call = %v, want %v", flags, n, got, want)
				}
			}
		}
	}

	// the call graph: what each of the three calls is, in the IR
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, "index", "-ir", irFile, "-rules", rules, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-graph", db)
	type call struct {
		Caller   string `json:"caller"`
		Kind     string `json:"kind"`
		Name     string `json:"name"`
		Implicit bool   `json:"implicit"`
		Callee   *struct {
			ID string `json:"id"`
		} `json:"callee"`
	}
	byCaller := map[string][]call{}
	for _, ln := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var l call
		if err := json.Unmarshal([]byte(ln), &l); err != nil {
			t.Fatalf("%v: %s", err, ln)
		}
		byCaller[l.Caller[strings.LastIndex(l.Caller, "#")+1:]] = append(byCaller[l.Caller[strings.LastIndex(l.Caller, "#")+1:]], l)
	}
	// d.sinkIt(x) on a dynamic: a builtin call with no name of the method and no callee, so no edge reaches sinkIt (the typed call has one)
	var inv []call
	for _, l := range byCaller["dynCallMissF"] {
		if l.Name == "dart:core#dynamic.invoke" {
			inv = append(inv, l)
		}
		if l.Callee != nil && strings.HasSuffix(l.Callee.ID, "Holder.sinkIt") {
			t.Errorf("dynCallMissF: an edge to sinkIt now: %+v", l)
		}
	}
	if len(inv) != 1 || inv[0].Kind != "builtin" || inv[0].Callee != nil {
		t.Errorf("dynCallMissF: want one builtin dart:core#dynamic.invoke without a callee, got %+v", inv)
	}
	hasEdge := func(caller, callee string) (edge, implicit bool) {
		for _, l := range byCaller[caller] {
			if l.Callee != nil && strings.HasSuffix(l.Callee.ID, "#"+callee) {
				edge = true
				implicit = implicit || l.Implicit
			}
		}
		return
	}
	if e, _ := hasEdge("typedCallF", "Holder.sinkIt"); !e {
		t.Errorf("typedCallF: no edge to Holder.sinkIt")
	}
	// a function value in a dynamic is a call of a value, with an edge
	if e, _ := hasEdge("dynFnF", "sinkFn"); !e {
		t.Errorf("dynFnF: no edge to sinkFn")
	}
	// Function.apply: a static call of a function without a body, and no implicit edge to the function it is given
	if e, _ := hasEdge("applyF", "Function.apply"); !e {
		t.Errorf("applyF: no call of Function.apply")
	}
	if e, _ := hasEdge("applyF", "sinkFn"); e {
		t.Errorf("applyF: an edge to sinkFn now (implicit std-callback): the case is fixed, pin it")
	}
}
