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
// in a `dynamic`, and `Function.apply(f, [x])`. The test pins the result, so that a fix shows as a failure to turn into the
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
	names := regexp.MustCompile(`(?m)^(?:void|Future<void>) (\w+)\(`).FindAllStringSubmatch(string(src), -1)
	if len(names) < 30 {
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
	// read as a command of words, as rivus does: `dart run ...` or a path; only blanks is the same as empty
	if bw := strings.Fields(os.Getenv("RIVUS_DART_EXTRACTOR")); len(bw) > 0 {
		// a built extractor (the one rivus finds itself) where `dart run` cannot write the pub cache
		cmd = exec.Command(bw[0], append(append([]string{}, bw[1:]...), dir)...)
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
		args := append([]string{"analyze", "-ir", irFile, "-rules", rules, "-rules", rulesOf(rules)}, flags...)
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
			// the case is the function that holds the source (the sink is in the callee, or in the case itself), or the one that holds
			// the sink (the source is in the callee)
			for _, fn := range []string{f.Source.Func, f.Sink.Func} {
				n := fn[strings.LastIndex(fn, "#")+1:]
				seen[n] = true
				if kinds[n] == nil {
					kinds[n] = map[string]bool{}
				}
				for _, u := range f.Uncertainties {
					kinds[n][u.Kind] = true
				}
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
			// Function.apply is modeled: it says nothing of not knowing what it calls
			for _, k := range []string{"assumed_call", "unmodeled_library_call"} {
				if seen[n] && kinds[n][k] {
					t.Errorf("%v: %s: uncertainty %s", flags, n, k)
				}
			}
		}
	}

	// the call graph: what each of the three calls is, in the IR
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, "index", "-ir", irFile, "-rules", rules, "-rules", rulesOf(rules), "-no-project-rules", "-db", db)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)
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
	// d.sinkIt(x) on a dynamic: a call named by the method, with an edge to each method of that name (as the typed call has)
	var named []call
	for _, l := range byCaller["dynCallF"] {
		if l.Name == "dart:core#dynamic.invoke" {
			t.Errorf("dynCallF: a dart:core#dynamic.invoke where the method has a candidate: %+v", l)
		}
		if l.Callee != nil && strings.HasSuffix(l.Callee.ID, "Holder.sinkIt") {
			named = append(named, l)
		}
	}
	if len(named) != 1 || named[0].Kind != "interface" || named[0].Name != "dart:core#dynamic.sinkIt" {
		t.Errorf("dynCallF: want one call dart:core#dynamic.sinkIt with an edge to Holder.sinkIt, got %+v", named)
	}
	// a name that no method has stays a builtin call with no callee
	var inv []call
	for _, l := range byCaller["dynUnknownRetF"] {
		if l.Name == "dart:core#dynamic.invoke" {
			inv = append(inv, l)
		}
	}
	if len(inv) != 1 || inv[0].Kind != "builtin" || inv[0].Callee != nil {
		t.Errorf("dynUnknownRetF: want one builtin dart:core#dynamic.invoke without a callee, got %+v", inv)
	}
	// a receiver whose class is not known may be a value of the SDK: the call of the candidates is joined by the model
	var cand, model int
	for _, l := range byCaller["sdkReceiverRetF"] {
		if l.Name == "dart:core#dynamic.invoke" && l.Callee == nil {
			model++
		}
		if l.Callee != nil && strings.HasSuffix(l.Callee.ID, "Padder.padLeft") {
			cand++
		}
	}
	if cand != 1 || model != 1 {
		t.Errorf("sdkReceiverRetF: want one call with an edge to Padder.padLeft and one dynamic.invoke, got %d and %d", cand, model)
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
	// the value of an extension type is of its representation type: a class narrows to that class's method, a type that is not a class
	// (a function type) does not narrow, and a class that has no such method leaves no candidate (the call is the model's)
	if e, _ := hasEdge("extensionTypeF", "Loud2.put"); !e {
		t.Errorf("extensionTypeF: no edge to Loud2.put")
	}
	if e, _ := hasEdge("extensionTypeF", "Quiet.put"); e {
		t.Errorf("extensionTypeF: an edge to Quiet.put: the representation type is a Loud2")
	}
	for _, m := range []string{"Loud2.put", "Quiet.put"} {
		if e, _ := hasEdge("extensionTypeFnF", m); !e {
			t.Errorf("extensionTypeFnF: no edge to %s: a representation type that is not a class does not narrow", m)
		}
	}
	for _, l := range byCaller["extensionTypeIntC"] {
		if l.Callee != nil && strings.HasSuffix(l.Callee.ID, ".put") {
			t.Errorf("extensionTypeIntC: an edge to %s: int has no put", l.Callee.ID)
		}
	}
	// `await d.m(x)` of a receiver whose class is not known is two calls (the candidates', and the model's) whose ways meet: each is awaited
	var awaited, calls int
	for _, ln := range strings.Split(strings.TrimSpace(string(stream)), "\n") {
		var row struct {
			Func struct {
				ID     string `json:"id"`
				Blocks []struct {
					Instrs []struct {
						Op     string `json:"op"`
						Await  bool   `json:"await"`
						Callee struct {
							Symbol string `json:"symbol"`
						} `json:"callee"`
					} `json:"instrs"`
				} `json:"blocks"`
			} `json:"func"`
		}
		// the other rows have a string or no "func": they are not what is looked for
		if json.Unmarshal([]byte(ln), &row) != nil || !strings.HasSuffix(row.Func.ID, "#awaitedUnknownC") {
			continue
		}
		for _, b := range row.Func.Blocks {
			for _, in := range b.Instrs {
				if in.Op == "call" && (in.Callee.Symbol == "dart:core#dynamic.put" || in.Callee.Symbol == "dart:core#dynamic.invoke") {
					calls++
					if in.Await {
						awaited++
					}
				}
			}
		}
	}
	if calls != 2 || awaited != 2 {
		t.Errorf("awaitedUnknownC: want 2 awaited calls, got %d of %d", awaited, calls)
	}
	// Function.apply: a static call of a function without a body, with an implicit edge to the function it is given
	if e, _ := hasEdge("applyF", "Function.apply"); !e {
		t.Errorf("applyF: no call of Function.apply")
	}
	if e, imp := hasEdge("applyF", "sinkFn"); !e || !imp {
		t.Errorf("applyF: want an implicit edge to sinkFn, got edge=%v implicit=%v", e, imp)
	}
}
