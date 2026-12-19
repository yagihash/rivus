package main

import (
	"os"
	"path/filepath"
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
		{Fixture: "x", Site: p("fixture.go", 4, 2), Callee: p("dep/dep.go", 7, 6), Name: "init", Implicit: true, Kind: "import-init"},
		{Fixture: "x", Site: p("fixture.go", 19, 1), Callee: p("fixture.go", 11, 8), Name: "func-lit", Implicit: true, Kind: "defer", Stmt: p("fixture.go", 11, 2)},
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
	// only the edge with a place on the callee is kept, and its site is the start of the call; the edge without a site is kept as such
	want := []CallEdge{
		{Site: p("fixture.go", 26, 2), Callee: p("fixture.go", 5, 6), Caller: "p.fixture", CalleeID: "p.first", Symbol: "p.first", Kind: "value"},
		{NoSite: true, Callee: p("fixture.go", 9, 6), Caller: "p.f", CalleeID: "p.g", Symbol: "p.g", Kind: "static"},
	}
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
	want := []SiteUncertainty{{At: p("fixture.go", 26, 2), Kind: "analysis:dynamic_dispatch"}, {At: p("fixture.go", 40, 3), Kind: "analysis:reflection"}}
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
	for _, c := range []struct {
		us   []SiteUncertainty
		want string
	}{{nil, "implicit_no_edge"}, {[]SiteUncertainty{{At: site, Kind: "dynamic_dispatch"}}, "implicit_uncertain"}} {
		rows = ClassifyCalls("dart", "fx", tr, &CallResult{Uncertainties: c.us})
		if got := classes(rows); got[0] != c.want {
			t.Errorf("no edge (%d uncertainties): %v, want %s", len(c.us), got, c.want)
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

// Files are collected by their base name, so a ground truth that names the main.go (or main.dart) of a fixture makes the whole file the scope of extra:
// an edge of the driver in it is compared with the other edges of that file, once its function ran (a line is in it). When no line names main.go the
// edges of the driver stay out (TestClassifyCallsExtra). This pins both sides.
func TestClassifyCallsDriverFileNamed(t *testing.T) {
	site, first, second := p("main.go", 61, 2), p("main.go", 5, 6), p("main.go", 9, 6)
	tr := []CallTruth{truth(site, first, "first", false)}
	res := &CallResult{src: goSource(), Edges: []CallEdge{
		edge(site, first, "p.main", "p.first", "static"),
		edge(p("main.go", 62, 2), second, "p.main", "p.second", "static"),  // main ran (a line is in it) and main.go is named: extra
		edge(p("other.go", 3, 2), second, "p.other", "p.second", "static"), // another file that no line names: out of scope
	}}
	if got := classes(ClassifyCalls("go", "fx", tr, res)); !reflect.DeepEqual(got, []string{"edge", "extra"}) {
		t.Fatalf("classes = %v", got)
	}
}

// A deferred call: the ground truth has the place where it ran (the end of the function) and the `defer` statement (stmt); rivus has the edge at the
// statement. The statement counts only for a deferred call.
func TestClassifyCallsDeferStmt(t *testing.T) {
	stmt, ran, callee := p("fixture.go", 7, 2), p("fixture.go", 20, 1), p("fixture.go", 22, 6)
	res := &CallResult{src: goSource(), Edges: []CallEdge{edge(stmt, callee, "p.fixture", "p.note", "static")}}
	deferred := CallTruth{Fixture: "fx", Site: ran, Callee: callee, Name: "note", Implicit: true, Kind: "defer", Stmt: stmt}
	other := deferred
	other.Kind = "drop" // another kind of line with a stmt: the place of the line is what is compared
	rows := ClassifyCalls("go", "fx", []CallTruth{deferred, other}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"implicit_edge", "implicit_no_edge"}) {
		t.Errorf("classes = %v", got)
	}
	// the edge of the statement is the line's edge: not extra
	if len(rows) != 2 {
		t.Errorf("rows = %+v", rows)
	}
	// a different callee at the statement is not the line's
	deferred.Callee = p("fixture.go", 26, 6)
	if got := classes(ClassifyCalls("go", "fx", []CallTruth{deferred}, res)); got[0] != "implicit_no_edge" {
		t.Errorf("other callee: %v", got)
	}
}

// The body of a range-over-func loop: rivus declares it at the `range` keyword, the ground truth at the `for`.
func TestClassifyCallsRangeBody(t *testing.T) {
	src := &Source{files: map[string]bool{"fixture.go": true}, startOf: map[Pos]Pos{p("fixture.go", 22, 12): p("fixture.go", 22, 7)}, forOf: map[Pos]Pos{p("fixture.go", 7, 11): p("fixture.go", 7, 2)}}
	in := `{"schema":"rivus.calls/1","site":"fixture.go:22:12","caller":"p.numbers","kind":"value","candidates":1,"callee":{"id":"p.fixture$1","symbol":"","decl":"fixture.go:7:11","has_body":true}}`
	edges, err := ParseCallEdges(strings.NewReader(in), src)
	if err != nil {
		t.Fatal(err)
	}
	edges[0].Callee = src.normalizeDecl(edges[0].Callee) // what callsOf does with Lang.Decl
	if edges[0].Callee != p("fixture.go", 7, 2) {
		t.Fatalf("callee = %v", edges[0].Callee)
	}
	rows := ClassifyCalls("go", "fx", []CallTruth{truth(p("fixture.go", 22, 7), p("fixture.go", 7, 2), "range-body", false)}, &CallResult{src: src, Edges: edges})
	if got := classes(rows); !reflect.DeepEqual(got, []string{"edge"}) {
		t.Errorf("classes = %v", got)
	}
}

func TestLoadSourceRangeStmt(t *testing.T) {
	dir := t.TempDir()
	code := "package main\n\nfunc f() {\n\tfor v := range g {\n\t\t_ = v\n\t}\n}\n\nfunc g(yield func(int) bool) {}\n"
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.normalizeDecl(p("fixture.go", 4, 11)); got != p("fixture.go", 4, 2) {
		t.Errorf("normalizeDecl = %v", got)
	}
	if got := s.normalizeDecl(p("fixture.go", 9, 6)); got != p("fixture.go", 9, 6) {
		t.Errorf("a function is not moved: %v", got)
	}
}

// A Dart method with an annotation: rivus declares it at the annotation, the ground truth at the method.
func TestDartDeclPlace(t *testing.T) {
	dir := t.TempDir()
	code := "class A {\n  int m() => 1;\n\n  @override\n  int n() {\n    return 2;\n  }\n\n  @a\n  @b\n  int o() => 3;\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "fixture.dart"), []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	f := dartDeclPlace(dir)
	for _, c := range []struct{ in, want Pos }{
		{p("fixture.dart", 2, 3), p("fixture.dart", 2, 3)},   // no annotation: as it is
		{p("fixture.dart", 4, 3), p("fixture.dart", 5, 3)},   // one annotation
		{p("fixture.dart", 9, 3), p("fixture.dart", 11, 3)},  // two
		{p("fixture.dart", 1, 1), p("fixture.dart", 1, 1)},   // the class
		{p("other.dart", 4, 3), p("other.dart", 4, 3)},       // a file that is not read
		{p("fixture.dart", 99, 1), p("fixture.dart", 99, 1)}, // a line out of the file
	} {
		if got := f(c.in); got != c.want {
			t.Errorf("%v -> %v, want %v", c.in, got, c.want)
		}
	}
}

// An edge that has no site (a call that the builder adds) is the edge of an implicit line, and of no other: it is not extra either.
func TestClassifyCallsNoSite(t *testing.T) {
	callee := p("fixture.go", 18, 6)
	e := CallEdge{NoSite: true, Callee: callee, Caller: "p.fixture", CalleeID: "p.numbers", Symbol: "p.numbers", Kind: "static"}
	res := &CallResult{src: goSource(), Edges: []CallEdge{e}}
	loop := truth(p("fixture.go", 7, 2), callee, "numbers", true)
	loop.Kind = "range-func"
	std := truth(p("fixture.go", 9, 2), callee, "numbers", true) // another kind: a pointer wrapper is not the call that the std library makes
	std.Kind = "tostring"
	rows := ClassifyCalls("go", "fx", []CallTruth{loop, truth(p("fixture.go", 30, 2), callee, "numbers", false), std}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"implicit_edge", "silent_miss", "implicit_no_edge"}) {
		t.Errorf("classes = %v", got)
	}
}

// An edge to a constructor that the list of rivus-bench names (no body, no probe) is counted apart (extra_unprobed): the ground truth cannot have it. Any
// other unmatched edge is extra.
func TestClassifyCallsUnprobed(t *testing.T) {
	site := p("fixture.dart", 20, 5)
	first := p("fixture.dart", 5, 3)
	ctor, bodyCtor, method := p("fixture.dart", 1, 1), p("fixture.dart", 9, 3), p("fixture.dart", 15, 3)
	listed := func(c Pos, id string) bool {
		return ctorName(id) == "Box" && (c.Line == 1 || c.Line == 7) || ctorName(id) == "Box.named" && c.Line == 2
	}
	res := &CallResult{bodiless: listed, Edges: []CallEdge{
		edge(site, first, "u#fixture", "u#first", "static"),
		{Site: site, Callee: ctor, Caller: "u#fixture", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},                        // the default constructor: in the list
		{Site: site, Callee: bodyCtor, Caller: "u#fixture", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},                    // a constructor that has a body: not in the list, extra
		{Site: site, Callee: method, Caller: "u#fixture", CalleeID: "u#Box.m", Symbol: "u#Box.m", Kind: "static"},                          // a method: extra
		{Site: site, Callee: p("fixture.dart", 2, 3), Caller: "u#fixture", CalleeID: "u#Box.named", Symbol: "u#Box.named", Kind: "static"}, // a named one that the list has: extra_unprobed
	}}
	rows := ClassifyCalls("dart", "fx", []CallTruth{truth(site, first, "first", false)}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"edge", "extra_unprobed", "extra", "extra", "extra_unprobed"}) {
		t.Errorf("classes = %v", got)
	}
	if CountCalls(rows)["dart"].Lines != 1 {
		t.Errorf("an extra_unprobed row is not a line of the ground truth: %+v", CountCalls(rows)["dart"])
	}
	// without the list nothing is set apart
	res.bodiless = nil
	if got := classes(ClassifyCalls("dart", "fx", []CallTruth{truth(site, first, "first", false)}, res)); got[1] != "extra" {
		t.Errorf("without the list: %v", got)
	}
}

func TestDartBodiless(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "truth", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	list := `[
{"col":7,"fixture":"a","kind":"implicit-default","line":5,"name":"Box","type":"Box"},
{"col":3,"fixture":"a","kind":"bodiless","line":9,"name":"Box.named","type":"Box"},
{"col":3,"fixture":"a","kind":"bodiless","line":12,"name":"Box.other","type":"Box"},
{"col":16,"fixture":"b","kind":"extension-type-representation","line":3,"name":"Meters","type":"Meters"}
]`
	if err := os.WriteFile(filepath.Join(bench, "truth", "dart", "_bodiless_ctors.json"), []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := dartBodiless(bench, "a")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		pos  Pos
		id   string
		want bool
	}{
		{p("fixture.dart", 1, 1), "file:///x/fixture.dart#Box.new", true}, // the default constructor has no place of its own
		{p("fixture.dart", 5, 1), "file:///x/fixture.dart#Box.new", true}, // the line of the list
		{p("fixture.dart", 9, 3), "file:///x/fixture.dart#Box.named", true},
		{p("fixture.dart", 1, 1), "file:///x/fixture.dart#Box.other", false},  // no place of its own, but the kind is not implicit-default
		{p("fixture.dart", 7, 3), "file:///x/fixture.dart#Box.new", false},    // a constructor that has a body, at another line
		{p("fixture.dart", 1, 1), "file:///x/fixture.dart#Other.new", false},  // another type
		{p("fixture.dart", 1, 1), "file:///x/fixture.dart#Meters.new", false}, // a constructor of the fixture b
		{p("fixture.dart", 9, 3), "file:///x/fixture.dart#Box.m", false},      // a method
	} {
		if got := a(c.pos, c.id); got != c.want {
			t.Errorf("%v %s: %v, want %v", c.pos, c.id, got, c.want)
		}
	}
	// a checkout without the list is an error, never "no constructor is bodiless"
	if _, err := dartBodiless(t.TempDir(), "a"); err == nil {
		t.Error("a missing list must be an error")
	}
}

// A call that the call graph says is unresolved (no callee at all) is an uncertainty at the place of the call.
func TestParseCallUnresolved(t *testing.T) {
	in := `{"schema":"rivus.calls/1","site":"fixture.go:26:7","caller":"p.fixture","kind":"interface","candidates":0,"name":"(error).Error","unresolved":"no_candidates"}
{"schema":"rivus.calls/1","site":"fixture.go:26:7","caller":"p.fixture","kind":"value","candidates":1,"callee":{"id":"p.first","symbol":"p.first","decl":"fixture.go:5:6","has_body":true}}
{"schema":"rivus.calls/1","caller":"p.f","kind":"builtin","candidates":0,"name":"builtin.append","unresolved":"no_candidates"}
`
	got, err := ParseCallUnresolved(strings.NewReader(in), goSource())
	if err != nil {
		t.Fatal(err)
	}
	want := []SiteUncertainty{{At: p("fixture.go", 26, 2), Kind: "graph:no_candidates"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// lazy-init and std-callback: the ground truth has the place where the call ran, rivus the place of the declaration (stmt) or of the call that is given
// the callback. The edge of the same statement and the same callee is the line's (and not extra); another callee or another statement is not.
func TestClassifyCallsStmtConvention(t *testing.T) {
	callee, other := p("fixture.dart", 3, 5), p("fixture.dart", 9, 5)
	lazy := CallTruth{Fixture: "fx", Site: p("fixture.dart", 22, 17), Callee: callee, Name: "init", Implicit: true, Kind: "lazy-init", Stmt: p("fixture.dart", 14, 3)}
	std := CallTruth{Fixture: "fx", Site: p("fixture.dart", 40, 8), Callee: callee, Name: "Box", Implicit: true, Kind: "std-callback"}
	otherKind := lazy
	otherKind.Kind = "getter"
	cases := []struct {
		name  string
		truth CallTruth
		site  Pos
		to    Pos
		match bool
	}{
		{"lazy-init at its declaration", lazy, p("fixture.dart", 14, 20), callee, true},
		{"lazy-init, another statement", lazy, p("fixture.dart", 13, 20), callee, false},
		{"lazy-init, another callee", lazy, p("fixture.dart", 14, 20), other, false},
		{"another kind with a stmt", otherKind, p("fixture.dart", 14, 20), callee, false},
		{"std-callback at the map", std, p("fixture.dart", 39, 11), callee, true},
		{"std-callback, a statement far before", std, p("fixture.dart", 30, 11), callee, false},
		{"std-callback, another callee", std, p("fixture.dart", 39, 11), other, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// p.main ran (the line of its call to p.g), so its edge that matches no line is extra, unless the convention takes it
			ran := p("fixture.dart", 50, 3)
			res := &CallResult{Edges: []CallEdge{edge(ran, other, "p.main", "p.g", "static"), edge(c.site, c.to, "p.main", "p.f", "static")}}
			rows := ClassifyCalls("dart", "fx", []CallTruth{c.truth, {Fixture: "fx", Site: ran, Callee: other, Name: "g"}}, res)[:1]
			if got := rows[0].Class == CallImplicitEdge; got != c.match {
				t.Errorf("rows = %+v, want match %v", rows, c.match)
			}
			all := ClassifyCalls("dart", "fx", []CallTruth{c.truth, {Fixture: "fx", Site: ran, Callee: other, Name: "g"}}, res)
			if extra := len(all) == 3; extra == c.match {
				t.Errorf("rows = %+v, want the edge to be extra: %v", all, !c.match)
			}
		})
	}
}

// An extra edge that only the flow layer's context edges give is counted apart (CallRow.Context, CallCounts.ExtraContext): when a call has the callee as
// a context edge and as an edge of its own, the edge of its own decides (the extra is of the structure layer); a context edge to the callee of a line is
// that line's edge, not an extra.
func TestClassifyCallsExtraContext(t *testing.T) {
	site, first, second, third := p("fixture.dart", 26, 2), p("fixture.dart", 5, 6), p("fixture.dart", 9, 6), p("fixture.dart", 12, 6)
	tr := []CallTruth{truth(site, first, "first", false)}
	ctx := func(e CallEdge) CallEdge { e.Context = true; return e }
	res := &CallResult{Edges: []CallEdge{
		ctx(edge(site, first, "p.fixture", "p.first", "value")),   // the line's edge, found by the context
		ctx(edge(site, second, "p.fixture", "p.second", "value")), // extra, of the flow layer only
		ctx(edge(site, second, "p.fixture", "p.second", "value")), // counted once
		ctx(edge(site, third, "p.fixture", "p.third", "value")),   // extra: a context edge and an edge of the call's own
		edge(site, third, "p.fixture", "p.third", "value"),
	}}
	rows := ClassifyCalls("dart", "fx", tr, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"edge", "extra", "extra"}) {
		t.Fatalf("classes = %v (%+v)", got, rows)
	}
	if rows[1].Context != true || !reflect.DeepEqual(rows[1].Detail, []string{"context", "value"}) {
		t.Errorf("a context edge only: %+v", rows[1])
	}
	if rows[2].Context || !reflect.DeepEqual(rows[2].Detail, []string{"value"}) {
		t.Errorf("an edge of the call's own as well: %+v", rows[2])
	}
	c := CountCalls(rows)["dart"]
	if c.Extra != 2 || c.ExtraContext != 1 || c.Lines != 1 {
		t.Errorf("counts = %+v, want extra 2 of which 1 context", c)
	}
}

func TestParseCallEdgesContext(t *testing.T) {
	in := `{"schema":"rivus.calls/1","site":"a.dart:3:4","caller":"c","kind":"value","candidates":0,"callee":{"id":"u#f","symbol":"u#f","decl":"a.dart:1:1","has_body":true},"context":true}
{"schema":"rivus.calls/1","site":"a.dart:3:4","caller":"c","kind":"value","candidates":1,"callee":{"id":"u#g","symbol":"u#g","decl":"a.dart:2:1","has_body":true}}
`
	edges, err := ParseCallEdges(strings.NewReader(in), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 2 || !edges[0].Context || edges[1].Context {
		t.Errorf("edges = %+v", edges)
	}
}
