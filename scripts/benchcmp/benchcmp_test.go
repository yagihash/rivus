package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const truthSrc = `{"fixture":"assignstmt--assign","flow":true,"func":"flow_a","id":"a","implicit":false,"sink":"fixture.go:50:2","source":"fixture.go:39:7"}
{"fixture":"assignstmt--assign","flow":true,"func":"flow_b","id":"b","implicit":false,"sink":"fixture.go:60:2","source":"fixture.go:55:7"}
{"fixture":"assignstmt--assign","flow":true,"func":"flow_c","id":"c","implicit":false,"sink":"fixture.go:70:2","source":"fixture.go:65:7"}

{"fixture":"assignstmt--assign","flow":false,"func":"ctrl_1","id":"c1","implicit":false,"sink":"fixture.go:80:2","source":"fixture.go:75:7"}
{"fixture":"assignstmt--assign","flow":false,"func":"ctrl_2","id":"c2","implicit":false,"sink":"fixture.go:90:2","source":"fixture.go:85:7"}
{"fixture":"assignstmt--assign","flow":false,"func":"ctrl_3","id":"c3","implicit":false,"sink":"fixture.go:99:2","source":"fixture.go:95:7"}
{"fixture":"ifstmt","flow":true,"func":"flow_i","id":"i","implicit":true,"sink":"fixture.go:10:2","source":"fixture.go:5:7"}
{"fixture":"ifstmt","flow":true,"func":"flow_j","id":"j","implicit":true,"sink":"fixture.go:20:2","source":"fixture.go:15:7"}
`

const resultSrc = `{"findings":[
 {"source":{"position":{"file":"fixture.go","line":39,"column":13}},"sink":{"position":{"file":"fixture.go","line":50,"column":6}},"confidence":"no_uncertainty_on_path"},
 {"source":{"position":{"file":"fixture.go","line":75,"column":13}},"sink":{"position":{"file":"fixture.go","line":80,"column":6}},"confidence":"no_uncertainty_on_path"},
 {"source":{"position":{"file":"fixture.go","line":85,"column":13}},"sink":{"position":{"file":"fixture.go","line":90,"column":6}},"confidence":"requires_review"},
 {"source":{"position":{"file":"fixture.go","line":5,"column":13}},"sink":{"position":{"file":"fixture.go","line":10,"column":6}},"confidence":"no_uncertainty_on_path"}
],"uncertainties":[
 {"func":"example.com/b.init"},
 {"func":"example.com/b.flow_b.func1","kind":"unmodeled_library_call"}
]}`

func TestClassify(t *testing.T) {
	rows, err := ParseTruth(strings.NewReader(truthSrc))
	if err != nil {
		t.Fatal(err)
	}
	res, err := ParseResult(strings.NewReader(resultSrc))
	if err != nil {
		t.Fatal(err)
	}
	want := []Class{Match, UncertainMiss, SilentMiss, FalsePositive, UncertainFalsePositive, ControlOK, ImplicitMatch, ImplicitSilentMiss}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d", len(rows), len(want))
	}
	for i, r := range rows {
		if got := Classify(r, res); got != want[i] {
			t.Errorf("%s: class %d, want %d", r.ID, got, want[i])
		}
	}
}

func TestTable(t *testing.T) {
	rows, _ := ParseTruth(strings.NewReader(truthSrc))
	res, _ := ParseResult(strings.NewReader(resultSrc))
	ty := Tally{}
	for _, r := range rows {
		ty.Add(r, res)
	}
	var a, b bytes.Buffer
	if err := WriteTable(&a, ty); err != nil {
		t.Fatal(err)
	}
	WriteTable(&b, ty)
	if a.String() != b.String() {
		t.Error("not deterministic")
	}
	lines := strings.Split(strings.TrimSpace(a.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("%d lines:\n%s", len(lines), a.String())
	}
	for i, want := range []string{"| assignstmt | 1 | 1 | 1 | 1 | 1 | 1 | 0 | 0 | 0 |", "| ifstmt | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 1 | 0 |", "| **合計** | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 0 |"} {
		if lines[i+2] != want {
			t.Errorf("line %d: %q, want %q", i+2, lines[i+2], want)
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
	for in, want := range map[string]string{"github.com/x/y.flow_a.func1": "flow_a", "main.flow_a": "flow_a", "x.f$1": "f", "": "", "noDot": "", "file:///x/y/fixture.dart#flow_a": "flow_a", "file:///x/fixture.dart#flow_a.<closure>": "flow_a"} {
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

// A fake rivus that prints a canned result: runBench reads the truth, runs it per fixture and tallies.
func TestRunBenchFakeRivus(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "truth", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bench, "truth", "go", "assignstmt--assign.flow.jsonl"), []byte(truthSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(t.TempDir(), "rivus")
	script := "#!/bin/sh\ncat <<'EOF'\n" + resultSrc + "\nEOF\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	ty, err := runBench(goLang(), fake, bench, 2)
	if err != nil {
		t.Fatal(err)
	}
	// the truth of the fixture is assignstmt rows (the ifstmt rows of truthSrc are counted under their own kind)
	if ty["assignstmt"][Match] != 1 || ty["ifstmt"][ImplicitMatch] != 1 {
		t.Errorf("tally: %v %v", *ty["assignstmt"], *ty["ifstmt"])
	}

	failing := filepath.Join(t.TempDir(), "rivus")
	os.WriteFile(failing, []byte("#!/bin/sh\necho incomplete >&2\nexit 4\n"), 0o755)
	if _, err := runBench(goLang(), failing, bench, 1); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("an exit of rivus other than 0 must be an error, got %v", err)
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

// Where there is no Dart, the run stops and says so; nothing is printed.
func TestDartNotRun(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "fixtures", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	t.Setenv("RIVUS_DART", "")
	var out bytes.Buffer
	err := runLangs(&out, "go,dart", "", "rivus", bench, 1)
	if err == nil || !strings.Contains(err.Error(), "実行していません") || out.Len() != 0 {
		t.Errorf("got %v, output %q", err, out.String())
	}
}
