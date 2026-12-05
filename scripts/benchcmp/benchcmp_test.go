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
	return Truth{Fixture: "x--y", ID: fn, Func: fn, Flow: flow, Implicit: implicit, Source: Pos{"fixture.go", sl, sc}, Sink: Pos{"fixture.go", kl, kc}}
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
		{"match with a caveat", callRow, result(t, src, []string{finding(14, 13, 16, 6)}, []string{unc("example.com/x.helper", "fixture.go")}), MatchCaveat},
		{"silent miss", plainRow, result(t, src, nil, nil), SilentMiss},
		{"uncertain miss, in the function", plainRow, result(t, src, nil, []string{unc("example.com/x.flow_plain.func1", "fixture.go")}), UncertainMiss},
		{"uncertain miss, in a callee", callRow, result(t, src, nil, []string{unc("example.com/x.helper", "fixture.go")}), UncertainMiss},
		{"false positive", row("flow_plain", false, false, 7, 7, 8, 2), result(t, src, []string{finding(7, 13, 8, 6)}, nil), FalsePositive},
		{"uncertain false positive", row("flow_call", false, false, 14, 7, 16, 2), result(t, src, []string{finding(14, 13, 16, 6)}, []string{unc("x.helper", "fixture.go")}), UncertainFalsePositive},
		{"control ok", row("flow_plain", false, false, 7, 7, 8, 2), result(t, src, nil, []string{unc("x.flow_plain", "fixture.go")}), ControlOK},
		// not counted: outside the fixture, no place, or a function that the row does not call
		{"uncertainty in the harness", plainRow, result(t, src, nil, []string{unc("x.flow_plain", "../../harness/rt/rt.go")}), SilentMiss},
		{"uncertainty without a place", plainRow, result(t, src, nil, []string{unc("x.flow_plain", "")}), SilentMiss},
		{"uncertainty in a function not called", plainRow, result(t, src, nil, []string{unc("x.helper", "fixture.go")}), SilentMiss},
		{"uncertainty in a method that is called", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, nil, []string{unc("x.(*T).m", "fixture.go")}), UncertainMiss},
		{"implicit flow classifies as a flow", row("flow_plain", true, true, 7, 7, 8, 2), result(t, src, []string{finding(7, 13, 8, 6)}, nil), Match},
	} {
		if got := Classify(tc.row, tc.res); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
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

const truthSrc = `{"fixture":"b--v","flow":true,"func":"flow_plain","id":"b","implicit":true,"sink":"fixture.go:8:2","source":"fixture.go:7:7"}
{"fixture":"a--v","flow":false,"func":"flow_plain","id":"z","implicit":false,"sink":"fixture.go:8:2","source":"fixture.go:7:7"}
{"fixture":"a--v","flow":true,"func":"flow_plain","id":"a","implicit":false,"sink":"fixture.go:8:2","source":"fixture.go:7:7"}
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
	want := "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\n" +
		"go\ta--v\ta\ta\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\ttrue\tfalse\tmatch\n" +
		"go\ta--v\ta\tz\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\tfalse\tfalse\tfalse_positive\n" +
		"go\tb--v\tb\tb\tflow_plain\tfixture.go:7:7\tfixture.go:8:2\ttrue\ttrue\tmatch\n"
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
	for i, w := range []string{"| go | a | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |", "| go | b | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |", "| go | **合計** | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 1 | 0 | 0 | 0 |"} {
		if lines[i+2] != w {
			t.Errorf("line %d: %q, want %q", i+2, lines[i+2], w)
		}
	}
}

func TestParseTruthErrors(t *testing.T) {
	for _, in := range []string{`{`, `{"fixture":"f","func":"x","source":"a:b:1","sink":"a:1:1"}`, `{"fixture":"f","func":"x","source":"a.go:1:1","sink":"nope"}`, `{"func":"x","source":"a.go:1:1","sink":"a.go:1:1"}`} {
		if _, err := ParseTruth(strings.NewReader(in)); err == nil {
			t.Errorf("no error for %s", in)
		}
	}
}

func TestKindAndFuncName(t *testing.T) {
	if Kind("assignstmt--assign") != "assignstmt" || Kind("ifstmt") != "ifstmt" {
		t.Error("Kind")
	}
	for in, want := range map[string]string{"github.com/x/y.flow_a.func1": "flow_a", "main.flow_a": "flow_a", "x.f$1": "f", "": "", "noDot": "", "file:///x/y/fixture.dart#flow_a": "flow_a", "file:///x/fixture.dart#flow_a.<closure>": "flow_a", "p.(*T).m": "T.m", "p.T.m.func2": "T.m", "p.init": "init", "gopkg.in/yaml.v3.F": "F", "gopkg.in/yaml.v3.F.func1": "F", "gopkg.in/yaml.v3.(*T).m": "T.m", "gopkg.in/yaml.v3.T.m": "T.m", "(*github.com/x/y.T).m": "T.m", "(github.com/x/y.T).m.func1": "T.m", "(*gopkg.in/yaml.v3.T).m": "T.m", "github.com/x/y/v2.F": "F"} {
		if got := funcName(in); got != want {
			t.Errorf("funcName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderRules(t *testing.T) {
	r, err := goLang().Rules("", "assignstmt--assign")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.source", "symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sink", "args: [0]"} {
		if !strings.Contains(r, want) {
			t.Errorf("rules lack %q:\n%s", want, r)
		}
	}
}

// A fake rivus that prints a canned result: runBench reads the truth, runs it per fixture and classifies.
func TestRunBenchFakeRivus(t *testing.T) {
	bench := t.TempDir()
	for _, d := range []string{filepath.Join("truth", "go"), filepath.Join("fixtures", "go", "b--v")} {
		if err := os.MkdirAll(filepath.Join(bench, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bench, "truth", "go", "b--v.flow.jsonl"), []byte(truthSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bench, "fixtures", "go", "b--v", "fixture.go"), []byte(fixtureSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(t.TempDir(), "rivus")
	out := `{"findings":[` + finding(7, 13, 8, 6) + `],"uncertainties":[]}`
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ncat <<'EOF'\n"+out+"\nEOF\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	rows, err := runBench(goLang(), fake, bench, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Class != Match || rows[1].Class != FalsePositive || rows[2].Class != Match {
		t.Errorf("rows: %+v", rows)
	}

	failing := filepath.Join(t.TempDir(), "rivus")
	if err := os.WriteFile(failing, []byte("#!/bin/sh\necho incomplete >&2\nexit 4\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := runBench(goLang(), failing, bench, 1); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("an exit of rivus other than 0 must be an error, got %v", err)
	}
}

// -results without the sources of the fixtures would compare places that are read differently: it is an error.
func TestFromResultsNeedsBench(t *testing.T) {
	if _, err := fromResults(t.TempDir(), t.TempDir(), ""); err == nil || !strings.Contains(err.Error(), "-bench") {
		t.Errorf("want an error that names -bench, got %v", err)
	}
}

func TestDartRules(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "harness", "rt", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	rt := filepath.Join(bench, "harness", "rt", "dart", "rt.dart")
	if err := os.WriteFile(rt, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := dartLang("").Rules(bench, "ifstatement--if")
	if err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.EvalSymlinks(rt)
	for _, want := range []string{"symbol: file://" + real + "#source", "symbol: file://" + real + "#sink", "symbol: file://" + real + "#t", "pure: true"} {
		if !strings.Contains(r, want) {
			t.Errorf("rules lack %q:\n%s", want, r)
		}
	}
}

func TestParseLangs(t *testing.T) {
	ls, err := parseLangs("go, dart", "")
	if err != nil || len(ls) != 2 || ls[0].Name != "go" || ls[1].Name != "dart" {
		t.Errorf("parseLangs: %v %v", ls, err)
	}
	for _, bad := range []string{"rust", "go,go", ""} {
		if _, err := parseLangs(bad, ""); err == nil {
			t.Errorf("parseLangs(%q) must fail", bad)
		}
	}
}

// Where there is no Dart, the run stops and says so; nothing is returned.
func TestDartNotRun(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "fixtures", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	t.Setenv("RIVUS_DART", "")
	rows, err := runLangs("go,dart", "", "rivus", bench, 1)
	if err == nil || !strings.Contains(err.Error(), "実行していません") || rows != nil {
		t.Errorf("got %v, rows %v", err, rows)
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
