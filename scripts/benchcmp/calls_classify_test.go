package main

import (
	"reflect"
	"strings"
	"testing"
)

func p(file string, line, col int) Pos { return Pos{File: file, Line: line, Col: col} }

// goSource is a fixture with a call whose opening parenthesis is at column 7 and whose expression starts at column 2.
func goSource() *Source {
	return &Source{files: map[string]bool{"fixture.go": true}, startOf: map[Pos]Pos{p("fixture.go", 26, 7): p("fixture.go", 26, 2)}}
}

func truth(site, callee Pos, name string, implicit bool) CallTruth {
	return CallTruth{Fixture: "fx", Site: site, Callee: callee, Name: name, Implicit: implicit}
}

func edge(site, callee Pos, caller, calleeID, kind string) CallEdge {
	return CallEdge{Site: site, Callee: callee, Caller: caller, CalleeID: calleeID, Symbol: "pkg." + calleeID, Kind: kind}
}

func classes(rows []CallRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Class.String())
	}
	return out
}

func TestParseCallTruth(t *testing.T) {
	in := `{"callee":"fixture.go:5:6 first","fixture":"x","implicit":false,"site":"fixture.go:26:2"}

{"callee":"dep/dep.go:7:6 init","fixture":"x","implicit":true,"kind":"import-init","site":"fixture.go:4:2"}
{"callee":"fixture.go:11:8 func-lit","fixture":"x","implicit":true,"kind":"defer","site":"fixture.go:19:1","stmt":"fixture.go:11:2"}
`
	got, err := ParseCallTruth(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := []CallTruth{
		{Fixture: "x", Site: p("fixture.go", 26, 2), Callee: p("fixture.go", 5, 6), Name: "first"},
		{Fixture: "x", Site: p("fixture.go", 4, 2), Callee: p("dep.go", 7, 6), Name: "init", Implicit: true, Kind: "import-init"},
		{Fixture: "x", Site: p("fixture.go", 19, 1), Callee: p("fixture.go", 11, 8), Name: "func-lit", Implicit: true, Kind: "defer"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if got[0].ID() != "fixture.go:5:6 first" {
		t.Errorf("ID = %q", got[0].ID())
	}
	for _, bad := range []string{
		`{"callee":"fixture.go:5:6","fixture":"x","site":"fixture.go:1:1"}`,
		`{"callee":"fixture.go:5:6 f","fixture":"x","site":"fixture.go"}`,
		`{"callee":"fixture.go:5:6 f","site":"fixture.go:1:1"}`,
		`not json`,
	} {
		if _, err := ParseCallTruth(strings.NewReader(bad)); err == nil {
			t.Errorf("no error for %s", bad)
		}
	}
}

func TestParseCallEdges(t *testing.T) {
	in := `{"schema":"rivus.calls/1","site":"fixture.go:26:7","caller":"p.fixture","kind":"value","candidates":2,"callee":{"id":"p.first","symbol":"p.first","decl":"fixture.go:5:6","has_body":true}}
{"schema":"rivus.calls/1","site":"main.go:61:20","caller":"p.main","kind":"static","candidates":1,"callee":{"id":"flag.String","symbol":"flag.String","has_body":false}}
{"schema":"rivus.calls/1","site":"fixture.go:30:3","caller":"p.fixture","kind":"value","candidates":0,"unresolved":"no_candidates"}
{"schema":"rivus.calls/1","caller":"p.f","kind":"static","candidates":1,"callee":{"id":"p.g","symbol":"p.g","decl":"fixture.go:9:6","has_body":true}}
{"schema":"rivus.calls/1","site":"fixture.go:31:2","caller":"p.f","kind":"builtin","candidates":0,"name":"builtin.append"}
`
	got, err := ParseCallEdges(strings.NewReader(in), goSource())
	if err != nil {
		t.Fatal(err)
	}
	// only the edge with a place on both sides is kept, and its site is the start of the call
	want := []CallEdge{{Site: p("fixture.go", 26, 2), Callee: p("fixture.go", 5, 6), Caller: "p.fixture", CalleeID: "p.first", Symbol: "p.first", Kind: "value"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if _, err := ParseCallEdges(strings.NewReader(`{"schema":"rivus.calls/2"}`), nil); err == nil {
		t.Error("another schema is not an error")
	}
}

func TestParseCallUncertainties(t *testing.T) {
	in := `{"uncertainties":[
 {"kind":"dynamic_dispatch","func":"p.fixture","position":{"file":"fixture.go","line":26,"column":7}},
 {"kind":"depth_limit","position":{"file":"","line":0,"column":0}},
 {"kind":"unmodeled_library_call","symbol":"github.com/yagihash/rivus-bench/harness/rt/go.T","position":{"file":"fixture.go","line":27,"column":2}},
 {"kind":"reflection","position":{"file":"/abs/dir/fixture.go","line":40,"column":3}}]}`
	got, err := ParseCallUncertainties(strings.NewReader(in), goSource())
	if err != nil {
		t.Fatal(err)
	}
	want := []SiteUncertainty{{At: p("fixture.go", 26, 2), Kind: "dynamic_dispatch"}, {At: p("fixture.go", 40, 3), Kind: "reflection"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// The three classes of a line, and the column that the two sides read differently (Go: the parenthesis against the start of the call).
func TestClassifyCallsThreeClasses(t *testing.T) {
	site := p("fixture.go", 26, 2)
	first, second, third := p("fixture.go", 5, 6), p("fixture.go", 9, 6), p("fixture.go", 13, 6)
	res := &CallResult{
		src:           goSource(),
		Edges:         []CallEdge{edge(site, first, "p.fixture", "p.first", "value")},
		Uncertainties: []SiteUncertainty{{At: site, Kind: "dynamic_dispatch"}},
	}
	// the same site: one callee has the edge, the other has none but the site has an uncertainty (uncertain)
	rows := ClassifyCalls("go", "fx", []CallTruth{truth(site, first, "first", false), truth(site, second, "second", false)}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"edge", "uncertain"}) {
		t.Fatalf("classes = %v", got)
	}
	if !reflect.DeepEqual(rows[0].Detail, []string{"value"}) || !reflect.DeepEqual(rows[1].Detail, []string{"dynamic_dispatch"}) {
		t.Errorf("details = %v, %v", rows[0].Detail, rows[1].Detail)
	}
	if rows[0].Callee != "fixture.go:5:6 first" || rows[0].Site != site {
		t.Errorf("row = %+v", rows[0])
	}
	// no edge, and the uncertainty is at another place: silent
	rows = ClassifyCalls("go", "fx", []CallTruth{truth(p("fixture.go", 30, 2), third, "third", false)}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"silent_miss"}) || len(rows[0].Detail) != 0 {
		t.Errorf("classes = %v, %+v", got, rows)
	}
}

// With columns (Go) a call at the same line but at another column is another call; without them (Dart) the lines are what is compared.
func TestClassifyCallsColumns(t *testing.T) {
	callee := p("fixture.go", 5, 6)
	e := edge(p("fixture.go", 26, 9), callee, "p.f", "p.first", "static")
	tr := []CallTruth{truth(p("fixture.go", 26, 2), callee, "first", false)}
	if got := classes(ClassifyCalls("go", "fx", tr, &CallResult{src: goSource(), Edges: []CallEdge{e}})); got[0] != "silent_miss" {
		t.Errorf("Go: another column of the same line: %v", got)
	}
	got := classes(ClassifyCalls("dart", "fx", tr, &CallResult{Edges: []CallEdge{e}}))
	if got[0] != "edge" {
		t.Errorf("Dart: lines only: %v", got)
	}
	// the column of the callee is the one of the name in the ground truth and of the declaration in Dart: only the line is compared there
	tr = []CallTruth{truth(p("fixture.dart", 25, 11), p("fixture.dart", 16, 5), "pair", false)}
	e = edge(p("fixture.dart", 25, 15), p("fixture.dart", 16, 1), "f", "pair", "static")
	if got := classes(ClassifyCalls("dart", "fx", tr, &CallResult{Edges: []CallEdge{e}})); got[0] != "edge" {
		t.Errorf("Dart callee column: %v", got)
	}
}

// An implicit line has two classes of its own, whatever rivus says of the site: it is never a silent miss.
func TestClassifyCallsImplicit(t *testing.T) {
	site, callee := p("fixture.dart", 80, 5), p("fixture.dart", 37, 16)
	tr := []CallTruth{truth(site, callee, "Box.+", true)}
	rows := ClassifyCalls("dart", "fx", tr, &CallResult{Edges: []CallEdge{edge(site, callee, "f", "Box.+", "static")}})
	if got := classes(rows); got[0] != "implicit_edge" || !rows[0].Implicit {
		t.Errorf("with the edge: %v", got)
	}
	for _, us := range [][]SiteUncertainty{nil, {{At: site, Kind: "dynamic_dispatch"}}} {
		rows = ClassifyCalls("dart", "fx", tr, &CallResult{Uncertainties: us})
		if got := classes(rows); got[0] != "implicit_no_edge" {
			t.Errorf("no edge (%d uncertainties): %v", len(us), got)
		}
	}
	if rows[0].Detail[0] != "dynamic_dispatch" {
		t.Errorf("the uncertainty is kept as a detail: %v", rows[0].Detail)
	}
}

// An edge that no line has is extra only in the scope of the ground truth.
func TestClassifyCallsExtra(t *testing.T) {
	site, first, second := p("fixture.go", 26, 2), p("fixture.go", 5, 6), p("fixture.go", 9, 6)
	tr := []CallTruth{truth(site, first, "first", false)}
	res := &CallResult{src: goSource(), Edges: []CallEdge{
		edge(site, first, "p.fixture", "p.first", "value"),
		edge(site, first, "p.fixture", "p.first", "value"),                     // the same edge again: it is the edge of the line
		edge(site, second, "p.fixture", "p.second", "value"),                   // the other candidate of the call: extra
		edge(site, second, "p.fixture", "p.second", "value"),                   // and it is counted once
		edge(p("fixture.go", 40, 2), second, "p.flow_x", "p.second", "static"), // in a function that did not run (a value-flow variant)
		edge(p("main.go", 61, 2), first, "p.main", "p.first", "static"),        // from the driver, a file that the ground truth does not name
		edge(site, p("lib.go", 3, 6), "p.fixture", "p.lib", "static"),          // to a function of another file (the harness, the library)
		edge(p("fixture.go", 27, 2), second, "p.first", "p.second", "static"),  // in a function that a line calls: ran
	}}
	rows := ClassifyCalls("go", "fx", tr, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"edge", "extra", "extra"}) {
		t.Fatalf("classes = %v (%+v)", got, rows)
	}
	for _, r := range rows[1:] {
		if r.Implicit || r.Lang != "go" || r.Fixture != "fx" || len(r.Detail) != 1 {
			t.Errorf("extra row = %+v", r)
		}
	}
	if !strings.HasPrefix(rows[1].Callee, "fixture.go:9:6 ") {
		t.Errorf("extra callee = %q", rows[1].Callee)
	}
}
