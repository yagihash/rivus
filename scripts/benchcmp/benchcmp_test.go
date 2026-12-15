package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// fixtureSrc is a fixture: flow_call calls helper, which has an uncertainty; flow_two has two calls on one line.
const fixtureSrc = `package main

func source() int { return 0 }
func sink(v int)  {}

func flow_plain() {
	x := source()
	sink(x)
}

func helper() { unknown() }

func flow_call() {
	x := source()
	helper()
	sink(x)
}

func flow_two() {
	sink(source() + source())
}

type T struct{}

func (T) m() {}

func flow_method(t T) {
	t.m()
}
`

func writeFixture(t *testing.T) *Source {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(fixtureSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := LoadSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// finding is a finding of rivus: the columns are the ones of the opening parenthesis of the call.
func finding(sl, sc, kl, kc int) string {
	return fmt.Sprintf(`{"source":{"position":{"file":"fixture.go","line":%d,"column":%d}},"sink":{"position":{"file":"fixture.go","line":%d,"column":%d}}}`, sl, sc, kl, kc)
}

// findingU is a finding that has uncertainties of its own (finding.uncertainties) of the given kinds.
func findingU(sl, sc, kl, kc int, kinds ...string) string {
	us := make([]string, len(kinds))
	for i, k := range kinds {
		us[i] = fmt.Sprintf(`{"kind":%q}`, k)
	}
	return fmt.Sprintf(`{"source":{"position":{"file":"fixture.go","line":%d,"column":%d}},"sink":{"position":{"file":"fixture.go","line":%d,"column":%d}},"uncertainties":[%s]}`, sl, sc, kl, kc, strings.Join(us, ","))
}

func unc(fn, file string) string {
	return fmt.Sprintf(`{"func":%q,"position":{"file":%q,"line":1,"column":1}}`, fn, file)
}

func result(t *testing.T, src *Source, findings []string, uncs []string) *Result {
	t.Helper()
	res, err := ParseResult(strings.NewReader(`{"findings":[`+strings.Join(findings, ",")+`],"uncertainties":[`+strings.Join(uncs, ",")+`]}`), src)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func row(fn string, flow, implicit bool, sl, sc, kl, kc int) Truth {
	return Truth{Fixture: "x--y", ID: fn, Func: fn, Flow: flow, Implicit: implicit, Source: Pos{"fixture.go", sl, sc}, Sink: Pos{"fixture.go", kl, kc}, Type: "int"}
}

// The seven classes, and the implicit flow.
func TestClassify(t *testing.T) {
	src := writeFixture(t)
	plainRow := row("flow_plain", true, false, 7, 7, 8, 2)
	callRow := row("flow_call", true, false, 14, 7, 16, 2)
	for _, tc := range []struct {
		name string
		row  Truth
		res  *Result
		want Class
	}{
		{"match", plainRow, result(t, src, []string{finding(7, 13, 8, 6)}, nil), Match},
		{"match with a caveat", callRow, result(t, src, []string{findingU(14, 13, 16, 6, "container_element_imprecision")}, nil), MatchCaveat},
		{"match: the uncertainty of the result in its callee is not counted", callRow, result(t, src, []string{finding(14, 13, 16, 6)}, []string{unc("example.com/x.helper", "fixture.go")}), Match},
		{"silent miss", plainRow, result(t, src, nil, nil), SilentMiss},
		{"uncertain miss, in the function", plainRow, result(t, src, nil, []string{unc("example.com/x.flow_plain.func1", "fixture.go")}), UncertainMiss},
		{"uncertain miss, in a callee", callRow, result(t, src, nil, []string{unc("example.com/x.helper", "fixture.go")}), UncertainMiss},
		{"false positive", row("flow_plain", false, false, 7, 7, 8, 2), result(t, src, []string{finding(7, 13, 8, 6)}, nil), FalsePositive},
		{"uncertain false positive", row("flow_call", false, false, 14, 7, 16, 2), result(t, src, []string{findingU(14, 13, 16, 6, "container_element_imprecision")}, nil), UncertainFalsePositive},
		{"false positive: the uncertainty of the result in its callee is not counted", row("flow_call", false, false, 14, 7, 16, 2), result(t, src, []string{finding(14, 13, 16, 6)}, []string{unc("x.helper", "fixture.go")}), FalsePositive},
		{"match: another finding of the same pair has no uncertainty, this one has", callRow, result(t, src, []string{finding(14, 13, 16, 6), findingU(14, 13, 16, 6, "k")}, nil), MatchCaveat},
		{"match: the uncertainty of a finding of another pair is not counted", callRow, result(t, src, []string{finding(14, 13, 16, 6), findingU(7, 13, 8, 6, "k")}, nil), Match},
		{"control ok", row("flow_plain", false, false, 7, 7, 8, 2), result(t, src, nil, []string{unc("x.flow_plain", "fixture.go")}), ControlOK},
		// not counted: outside the fixture, no place, or a function that the row does not call
		{"uncertainty in the harness", plainRow, result(t, src, nil, []string{unc("x.flow_plain", "../../harness/rt/rt.go")}), SilentMiss},
		{"uncertainty without a place", plainRow, result(t, src, nil, []string{unc("x.flow_plain", "")}), SilentMiss},
		{"uncertainty in a function not called", plainRow, result(t, src, nil, []string{unc("x.helper", "fixture.go")}), SilentMiss},
		{"uncertainty in a method that is called", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, nil, []string{unc("x.(*T).m", "fixture.go")}), UncertainMiss},
		{"implicit flow is its own class", row("flow_plain", true, true, 7, 7, 8, 2), result(t, src, []string{finding(7, 13, 8, 6)}, nil), ImplicitReported},
	} {
		if got := Classify(tc.row, tc.res); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// The kinds of the uncertainties of the finding that reports a row are in the row and in the TSV.
func TestRowKinds(t *testing.T) {
	src := writeFixture(t)
	res := result(t, src, []string{findingU(14, 13, 16, 6, "path_note", "container_element_imprecision"), findingU(14, 13, 16, 6, "path_note")}, nil)
	rows := ClassifyAll("go", []Truth{row("flow_call", true, false, 14, 7, 16, 2)}, res)
	if rows[0].Class != MatchCaveat || strings.Join(rows[0].Kinds, ",") != "container_element_imprecision,path_note" {
		t.Fatalf("class %s kinds %v", rows[0].Class, rows[0].Kinds)
	}
	var b bytes.Buffer
	if err := WriteTSV(&b, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(b.String(), "\tcontainer_element_imprecision,path_note\tint\t\n") {
		t.Errorf("tsv: %q", b.String())
	}
}

// Two sources on one line are told apart by their columns; a finding at the other column is not the row.
func TestColumns(t *testing.T) {
	src := writeFixture(t)
	// line 20: sink(source() + source()): sink at 2 (parenthesis 6), source at 7 (parenthesis 13) and at 18 (parenthesis 24)
	first := row("flow_two", true, false, 20, 7, 20, 2)
	second := row("flow_two", true, false, 20, 18, 20, 2)
	res := result(t, src, []string{finding(20, 13, 20, 6)}, nil)
	if got := Classify(first, res); got != Match {
		t.Errorf("first source: %s", got)
	}
	if got := Classify(second, res); got != SilentMiss {
		t.Errorf("second source: %s", got)
	}
	rows := ClassifyAll("go", []Truth{first, second}, res)
	if rows[0].LineOnly || !rows[1].LineOnly {
		t.Errorf("LineOnly: %v %v", rows[0].LineOnly, rows[1].LineOnly)
	}
}

func TestReach(t *testing.T) {
	src := writeFixture(t)
	for fn, want := range map[string][]string{"flow_call": {"flow_call", "helper", "sink", "source"}, "flow_plain": {"flow_plain", "sink", "source"}, "flow_method": {"T.m", "flow_method"}} {
		var got []string
		for k := range src.Reach(fn) {
			got = append(got, k)
		}
		sort.Strings(got)
		if !slices.Equal(got, want) {
			t.Errorf("Reach(%s) = %v, want %v", fn, got, want)
		}
	}
}

const truthSrc = `{"fixture":"b--v","flow":true,"func":"flow_plain","id":"b","implicit":true,"sink":"fixture.go:8:2","source":"fixture.go:7:7","type":"int"}
{"fixture":"a--v","flow":false,"func":"flow_plain","id":"z","implicit":false,"sink":"fixture.go:8:2","source":"fixture.go:7:7","type":"string"}
{"fixture":"a--v","flow":true,"func":"flow_plain","id":"a","implicit":false,"sink":"fixture.go:8:2","sink_type":"int","source":"fixture.go:7:7","type":"string"}
`

func TestTSVAndSummary(t *testing.T) {
	src := writeFixture(t)
	truth, err := ParseTruth(strings.NewReader(truthSrc))
	if err != nil {
		t.Fatal(err)
	}
	res := result(t, src, []string{finding(7, 13, 8, 6)}, nil)
	rows := ClassifyAll("go", truth, res)
	SortRows(rows)
	var a, b bytes.Buffer
	if err := WriteTSV(&a, rows); err != nil {
		t.Fatal(err)
	}
	WriteTSV(&b, rows)
	if a.String() != b.String() {
		t.Error("not deterministic")
	}
	want := "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\tuncertainty_kinds\ttype\tsink_type\n" +
		"go\ta--v\ta\ta\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\ttrue\tfalse\tmatch\tfalse\tfalse\t\tstring\tint\n" +
		"go\ta--v\ta\tz\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\tfalse\tfalse\tfalse_positive\tfalse\tfalse\t\tstring\t\n" +
		"go\tb--v\tb\tb\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\ttrue\ttrue\timplicit_reported\tfalse\tfalse\t\tint\t\n"
	if a.String() != want {
		t.Errorf("tsv:\n%s\nwant:\n%s", a.String(), want)
	}
	var s bytes.Buffer
	if err := WriteSummary(&s, NewTally(rows)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(s.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("%d lines:\n%s", len(lines), s.String())
	}
	for i, w := range []string{"| go | a | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |", "| go | b | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 0 |", "| go | **合計** | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 1 | 0 |"} {
		if lines[i+2] != w {
			t.Errorf("line %d: %q, want %q", i+2, lines[i+2], w)
		}
	}
}

func TestParseTruthErrors(t *testing.T) {
	for _, in := range []string{`{`, `{"fixture":"f","func":"x","source":"a.go:1:1","sink":"a.go:1:1"}`, `{"fixture":"f","func":"x","source":"a:b:1","sink":"a:1:1","type":"int"}`, `{"fixture":"f","func":"x","source":"a.go:1:1","sink":"nope","type":"int"}`, `{"func":"x","source":"a.go:1:1","sink":"a.go:1:1","type":"int"}`} {
		if _, err := ParseTruth(strings.NewReader(in)); err == nil {
			t.Errorf("no error for %s", in)
		}
	}
}

func TestKindAndFuncName(t *testing.T) {
	if Kind("assignstmt--assign") != "assignstmt" || Kind("ifstmt") != "ifstmt" {
		t.Error("Kind")
	}
	for in, want := range map[string]string{"github.com/x/y.flow_a.func1": "flow_a", "main.flow_a": "flow_a", "x.f$1": "f", "": "", "noDot": "", "file:///x/y/fixture.dart#flow_a": "flow_a", "file:///x/fixture.dart#flow_a.<closure>": "flow_a", "p.(*T).m": "T.m", "p.T.m.func2": "T.m", "p.init": "init", "gopkg.in/yaml.v3.F": "F", "gopkg.in/yaml.v3.F.func1": "F", "gopkg.in/yaml.v3.(*T).m": "T.m", "gopkg.in/yaml.v3.T.m": "T.m", "(*github.com/x/y.T).m": "T.m", "(github.com/x/y.T).m.func1": "T.m", "(*gopkg.in/yaml.v3.T).m": "T.m", "github.com/x/y/v2.F": "F", "main.v2.func1": "v2", "p.v2.m": "v2.m", "gopkg.in/yaml.v3.v2.m": "v2.m"} {
		if got := funcName(in); got != want {
			t.Errorf("funcName(%q) = %q, want %q", in, got, want)
		}
	}
}

// -results without the sources of the fixtures would compare places that are read differently: it is an error.
func TestFromResultsNeedsBench(t *testing.T) {
	if _, err := fromResults(t.TempDir(), t.TempDir(), ""); err == nil || !strings.Contains(err.Error(), "-bench") {
		t.Errorf("want an error that names -bench, got %v", err)
	}
}

func TestParseLangs(t *testing.T) {
	ls, err := parseLangs("go, dart")
	if err != nil || len(ls) != 2 || ls[0].Name != "go" || ls[1].Name != "dart" {
		t.Errorf("parseLangs: %v %v", ls, err)
	}
	for _, bad := range []string{"swift", "go,go", ""} {
		if _, err := parseLangs(bad); err == nil {
			t.Errorf("parseLangs(%q) must fail", bad)
		}
	}
}

// Without the source of the fixture (Dart) the columns of rivus cannot be read as the ones of the ground truth: only the lines are compared.
func TestLineOnlyWithoutSource(t *testing.T) {
	res := result(t, nil, []string{finding(7, 13, 8, 6)}, nil)
	if got := Classify(row("flow_plain", true, false, 7, 7, 8, 2), res); got != Match {
		t.Errorf("got %s", got)
	}
}

// rivus exits 0 with packages it could not build (summary.unread) or with an analysis that did not finish (summary.incomplete): the flows lost
// there must not be counted as misses; the fixture is an error.
func TestParseResultUnreadAndIncomplete(t *testing.T) {
	for name, in := range map[string]string{
		"unread":     `{"findings":[],"uncertainties":[],"summary":{"unread":{"packages":1,"functions":3,"top":[]}}}`,
		"skipped":    `{"findings":[],"summary":{"unread":{"packages":0,"functions":0,"skipped_languages":[{"lang":"dart","why":"not-installed"}]}}}`,
		"incomplete": `{"findings":[],"summary":{"incomplete":true,"incomplete_reasons":["timeout"]}}`,
	} {
		if _, err := ParseResult(strings.NewReader(in), nil); err == nil || !strings.Contains(err.Error(), "summary.") {
			t.Errorf("%s: want an error, got %v", name, err)
		}
	}
	if _, err := ParseResult(strings.NewReader(`{"findings":[],"uncertainties":[],"summary":{"incomplete":false,"incomplete_reasons":[]}}`), nil); err != nil {
		t.Errorf("a complete run is not an error: %v", err)
	}
}

// A limit of the clock makes the result depend on the load of the machine: the fixture is an error, so no count and no baseline come of it.
func TestParseResultClockLimits(t *testing.T) {
	for name, st := range map[string]string{
		"load_dependent": `{"load_dependent":true}`,
		"func_timeouts":  `{"func_timeouts":1}`,
		"run_timeouts":   `{"run_timeouts":2}`,
		"timed_out":      `{"timed_out":true}`,
	} {
		in := `{"findings":[],"uncertainties":[],"stats":` + st + `}`
		if _, err := ParseResult(strings.NewReader(in), nil); err == nil || !strings.Contains(err.Error(), "clock") {
			t.Errorf("%s: want an error, got %v", name, err)
		}
	}
	ok := `{"findings":[],"uncertainties":[],"stats":{"load_dependent":false,"func_timeouts":0,"run_timeouts":0,"timed_out":false}}`
	if _, err := ParseResult(strings.NewReader(ok), nil); err != nil {
		t.Errorf("no limit reached is not an error: %v", err)
	}
}

// A row has the type of its value and, when the sink has another, the type of the sink; a row without `type` (a ground truth older than v0.3.0) is an
// error, never an int.
func TestParseTruthTypes(t *testing.T) {
	truth, err := ParseTruth(strings.NewReader(truthSrc))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [][2]string{{"int", ""}, {"string", ""}, {"string", "int"}} {
		if truth[i].Type != want[0] || truth[i].SinkType != want[1] {
			t.Errorf("row %d: type %q sink_type %q, want %v", i, truth[i].Type, truth[i].SinkType, want)
		}
	}
	_, err = ParseTruth(strings.NewReader(`{"fixture":"f","flow":true,"func":"x","id":"i","source":"a.go:1:1","sink":"a.go:2:1"}`))
	if err == nil || !strings.Contains(err.Error(), "type") {
		t.Errorf("a row without type must be an error that names it, got %v", err)
	}
}

// The summary is a section for each type, int first; the rows of a type are not counted in the section of another.
func TestSummaryByType(t *testing.T) {
	src := writeFixture(t)
	truth, err := ParseTruth(strings.NewReader(truthSrc))
	if err != nil {
		t.Fatal(err)
	}
	rows := ClassifyAll("go", truth, result(t, src, []string{finding(7, 13, 8, 6)}, nil))
	SortRows(rows)
	var b bytes.Buffer
	if err := writeByType(&b, rows); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	i, j := strings.Index(out, "## 型: int (1 行)"), strings.Index(out, "## 型: string (2 行)")
	if i < 0 || j < 0 || i > j {
		t.Fatalf("sections:\n%s", out)
	}
	if !strings.Contains(out[i:j], "| go | b | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 0 |") || strings.Contains(out[i:j], "| go | a |") {
		t.Errorf("int section:\n%s", out[i:j])
	}
	if !strings.Contains(out[j:], "| go | **合計** | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |") {
		t.Errorf("string section:\n%s", out[j:])
	}
}

// A numeric_stop of Rust names its function as a path of "::"; the other kinds are not attributed (they stay as they were).
func TestUncertaintyFuncRust(t *testing.T) {
	for _, c := range []struct{ kind, sym, want string }{
		{"numeric_stop", "cmp_lt::fixture::flow_left_string", "flow_left_string"},
		{"numeric_stop", "cmp_lt::fixture::P::eq", "eq"},
		{"numeric_stop", "github.com/x/y.flow_a.func1", "flow_a"},
		{"numeric_stop", "file:///x/fixture.dart#flow_a", "flow_a"},
		{"unmodeled_library_call", "cmp_lt::fixture::flow_left_string", ""},
	} {
		if got := uncertaintyFunc(c.kind, c.sym); got != c.want {
			t.Errorf("uncertaintyFunc(%q, %q) = %q, want %q", c.kind, c.sym, got, c.want)
		}
	}
}

// A row of Rust with a path (a combo) whose function has a numeric_stop on a line off the path is an uncertain_miss; any other kind there is not.
func TestRustStopCountsForPathRow(t *testing.T) {
	row := Truth{Func: "flow_a_elem", OnPath: true, Source: Pos{File: "fixture.rs", Line: 10}, Sink: Pos{File: "fixture.rs", Line: 30}}
	res := func(kind string) *Result {
		return &Result{Uncertainties: []Uncertainty{{Kind: kind, Pos: Pos{File: "fixture.rs", Line: 20}, Func: "flow_a_elem", InFixture: true, RustStop: kind == "numeric_stop"}}}
	}
	if !res("numeric_stop").uncertainForRow(row) {
		t.Error("numeric_stop of the function off the path lines is not counted")
	}
	if res("unmodeled_library_call").uncertainForRow(row) {
		t.Error("another kind off the path lines is counted")
	}
}
