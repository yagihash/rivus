package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fixed cases of the calls whose callee the structure-only graph (`rivus index`, no analysis of the flow) did not follow, or
// that it listed twice: testdata/{dart,go,rust}/cases/callgraph_values.

// A call of a function value that the structure-only index has no function for is not "no_candidates" (there is none): rivus did not
// follow it, and it says so with "implicit_callee_unknown" (once: not also as a call with no callee).
func TestDartGraphCallsValuesNotFollowed(t *testing.T) {
	t.Parallel()
	f := dartFixture(t, "callgraph_values")
	rules := modelAndRules(t, `model: test/callgraph_values
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:callgraph_values/values.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:callgraph_values/values.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	tmp := t.TempDir()
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", f.ir, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)
	perSite := map[string]int{}
	values := 0
	for _, l := range parseCalls(t, out) {
		if l.Unresolved == "no_candidates" && l.Kind == "value" {
			t.Errorf("%s: a call of a function value is \"no_candidates\": %v", l.Site, l)
		}
		if l.Kind == "value" && l.Candidates == 0 {
			values++
			if l.Unresolved != "implicit_callee_unknown" || l.Callee != nil {
				t.Errorf("%s: unresolved %q callee %v, want implicit_callee_unknown with no callee", l.Site, l.Unresolved, l.Callee)
			}
			perSite[l.Caller+" "+l.Site]++
		}
	}
	for s, n := range perSite {
		if n != 1 {
			t.Errorf("%s is listed %d times, want once", s, n)
		}
	}
	if values < 11 {
		t.Errorf("%d calls of a function value without a candidate, want at least the 11 of the fixture\n%s", values, out)
	}
}

const callgraphGoMod = "module example.com/cv\n\ngo 1.22\n"

func callgraphGoIndex(t *testing.T) (dir, db string) {
	t.Helper()
	src, err := os.ReadFile("../../testdata/go/cases/callgraph_values/values.go")
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), callgraphGoMod)
	write(t, filepath.Join(dir, "values.go"), string(src))
	db = filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-db", db, "-C", dir, "./...")
	return dir, db
}

// A closure that the call itself makes (go func(){}(), defer func(){}(), func(){}()) is called by a static call: the path through it is
// certain, not "uncertain".
func TestGoGraphCallsClosureOnTheSpot(t *testing.T) {
	t.Parallel()
	dir, db := callgraphGoIndex(t)
	n := 0
	for _, l := range parseCalls(t, runIn(t, binary, dir, nil, "graph", "calls", "-db", db)) {
		if strings.Contains(l.Caller, "onTheSpot") && l.Callee != nil && strings.Contains(l.Callee.ID, "onTheSpot$") {
			n++
			if l.Kind != "static" || l.Candidates != 1 {
				t.Errorf("%s: kind %q candidates %d, want a static call with one candidate", l.Site, l.Kind, l.Candidates)
			}
		}
	}
	if n != 3 {
		t.Errorf("%d calls of the closures of onTheSpot, want 3", n)
	}
	var p struct{ Certainty string }
	if err := json.Unmarshal(runIn(t, binary, dir, nil, "graph", "path", "-db", db, "--from", "cv.onTheSpot", "--to", "cv.t9"), &p); err != nil {
		t.Fatal(err)
	}
	if p.Certainty != "certain" {
		t.Errorf("certainty of onTheSpot -> t9 = %q, want certain", p.Certainty)
	}
}

// The conversion of a function to a named function type is one reference of the function, not two (one of them with no place).
func TestGoGraphCallersRefsOnce(t *testing.T) {
	t.Parallel()
	dir, db := callgraphGoIndex(t)
	var r struct {
		Edges []struct{ From, To, At, Kind string }
	}
	if err := json.Unmarshal(runIn(t, binary, dir, nil, "graph", "callers", "-db", db, "--refs", "cv.h9"), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Edges) != 1 || r.Edges[0].Kind != "ref" || r.Edges[0].At == "" {
		t.Errorf("edges to h9 = %+v, want one reference of refOnce, with a place", r.Edges)
	}
}

// A search that stops at a call says why: the call was not followed (rivus does not know where it goes), not "none".
func TestGoGraphCalleesFrontierReason(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), callgraphGoMod)
	write(t, filepath.Join(dir, "a.go"), "package a\n\nfunc Run(f func()) { f() }\n")
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-db", db, "-C", dir, "./...")
	var r struct {
		Frontier []struct{ Kind, Reason string }
	}
	if err := json.Unmarshal(runIn(t, binary, dir, nil, "graph", "callees", "-db", db, "cv.Run"), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Frontier) != 1 || r.Frontier[0].Reason != "not_followed" {
		t.Errorf("frontier = %+v, want one call with reason not_followed", r.Frontier)
	}
}

// A closure that the call itself makes ((|| t9())()) is called by a static call, as in Go: the call is not a call of a function value.
func TestRustGraphCallsClosureOnTheSpot(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	for _, f := range []string{"Cargo.toml", "Cargo.lock", "src/main.rs"} {
		src, err := os.ReadFile(filepath.Join("../../testdata/rust/cases/callgraph_values", f))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, f), string(src))
	}
	n := 0
	for _, l := range parseCalls(t, rustGraphCalls(t, bin, dir)) {
		if strings.Contains(l.Caller, "on_the_spot") && l.Callee != nil && strings.Contains(l.Callee.ID, "closure") {
			n++
			if l.Kind != "static" || l.Candidates != 1 {
				t.Errorf("%s: kind %q candidates %d, want a static call with one candidate", l.Site, l.Kind, l.Candidates)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d calls of the closure of on_the_spot, want 1", n)
	}
}
