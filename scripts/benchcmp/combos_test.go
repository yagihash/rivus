package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileKey(t *testing.T) {
	for in, want := range map[string]string{
		"fixture.go":                "fixture.go",
		"./fixture.go":              "fixture.go",
		"carrier/carrier.go":        "carrier/carrier.go",
		"carrier/../carrier.go":     "carrier.go",
		"/abs/harness/rt/go/rt.go":  "rt.go",
		"/abs/fixtures/go/x/dep.go": "dep.go",
		"":                          "",
	} {
		if got := fileKey(in); got != want {
			t.Errorf("fileKey(%q) = %q, want %q", in, got, want)
		}
	}
	// the file of the context file and the one of the context pkg have one name: they stay apart
	a, _ := parseLoc("carrier.go:11:2")
	b, _ := parseLoc("carrier/carrier.go:11:2")
	if a == b {
		t.Errorf("carrier.go and carrier/carrier.go are one place: %v", a)
	}
}

func TestReadComboTags(t *testing.T) {
	in := `{"combo":"go-x@call","ctx":"call","fixture":"x"}

{"combo":"go-x@pkg","ctx":"pkg","fixture":"x"}
`
	tags, err := readComboTags([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0].Ctx != "call" || tags[1].Combo != "go-x@pkg" {
		t.Fatalf("tags = %+v", tags)
	}
	if _, err := readComboTags([]byte(`{"fixture":"x"}`)); err == nil {
		t.Error("a line without ctx is read")
	}
}

// writeFiles writes the files (path below dir -> content).
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// a combo fixture of Go: the context pkg calls a function of the package below the fixture
var goComboFiles = map[string]string{
	"fixture.go": `package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/x/carrier"
)

func flow_a__pkg() {rt.P("fixture.go:8:6 flow_a__pkg")
	carrier.CtxPkgE(source())
}
`,
	"carrier/carrier.go": `package carrier

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func CtxPkgE(v int) {rt.P("carrier/carrier.go:5:6 CtxPkgE")
	sink(v)
}

func sink(v int) { rt.Sink(v) }
`,
}

func TestLoadSourceTree(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, goComboFiles)
	src, err := LoadSourceTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !src.files["carrier/carrier.go"] || !src.inside("carrier/carrier.go") {
		t.Errorf("carrier/carrier.go is not a file of the fixture: %v", src.files)
	}
	if r := src.ReachExact("flow_a__pkg"); !r["CtxPkgE"] || !r["sink"] {
		t.Errorf("the reach of flow_a__pkg has no carrier.CtxPkgE or its sink: %v", r)
	}
	// LoadSource (the fixtures of truth/<lang>) reads the files of the directory only, as before
	flat, err := LoadSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	if flat.files["carrier/carrier.go"] || flat.ReachExact("flow_a__pkg")["CtxPkgE"] {
		t.Errorf("LoadSource reads the package below: %v", flat.files)
	}
}

func TestProbedPlaces(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, goComboFiles)
	writeFiles(t, dir, map[string]string{"fixture.dart": "class B {\n  B._(this.n);\n  factory B(int n) {\n    p('fixture.dart:3:11 B');\n    return B._(n);\n  }\n}\n"})
	unprobed, err := probedPlaces(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		at   string
		want bool
	}{
		{"carrier/carrier.go:5:6", false}, // CtxPkgE has a probe
		{"carrier/carrier.go:9:6", true},  // sink has none
		{"fixture.go:8:6", false},
		{"main.go:3:6", false}, // not a file of the fixture
	} {
		p, _ := parseLoc(c.at)
		if got := unprobed(p, ""); got != c.want {
			t.Errorf("unprobed(%s) = %v, want %v", c.at, got, c.want)
		}
	}
	lines, err := probedPlaces(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	for at, want := range map[string]bool{"fixture.dart:3:3": false, "fixture.dart:2:3": true, "fixture.dart:1:1": true} {
		p, _ := parseLoc(at)
		if got := lines(p, ""); got != want {
			t.Errorf("unprobed(%s) by lines = %v, want %v", at, got, want)
		}
	}
}

func TestComboLangNoTruth(t *testing.T) {
	bench := t.TempDir()
	if _, ok, err := comboLang(registry["rust"], bench, t.TempDir()); ok || err != nil {
		t.Errorf("a language without combos/<lang>/truth: ok %v, err %v", ok, err)
	}
	writeFiles(t, bench, map[string]string{"combos/x/truth/x.flow.jsonl": "{}\n"})
	if _, _, err := comboLang(Lang{Name: "x"}, bench, t.TempDir()); err == nil {
		t.Error("a language with a combo truth that benchcmp cannot run is not an error")
	}
}

func TestCountCombos(t *testing.T) {
	row := func(ctx string, c Class) ComboRow {
		return ComboRow{Row: Row{Lang: "go", Truth: Truth{Fixture: "x"}, Class: c}, Ctx: ctx, Combo: "go-x@" + ctx}
	}
	call := func(ctx string, c CallClass) ComboCallRow {
		r := ComboCallRow{CallRow: CallRow{Lang: "go", Fixture: "x", Class: c}, Ctx: ctx}
		if ctx != "" {
			r.Combo = "go-x@" + ctx
		}
		return r
	}
	results := []comboResult{
		{Lang: "go", Rows: []ComboRow{row("pkg", SilentMiss), row("call", Match), row("call", ControlOK)},
			Calls: []ComboCallRow{call("call", CallEdgeFound), call("pkg", CallSilentMiss), call("", CallExtra), call("", CallExtraUnprobed)}},
		{Lang: "rust", NoTruth: true},
	}
	j := countCombos(results, true)
	if got := j.Flow["go"].Contexts["pkg"].Classes["silent_miss"]; got != 1 {
		t.Errorf("silent_miss of pkg = %d", got)
	}
	if got := j.Flow["go"].Contexts["call"]; got.Rows != 2 || got.Classes["match"] != 1 {
		t.Errorf("call = %+v", got)
	}
	if got := j.Calls["go"]; got.Total.Lines != 2 || got.Total.Extra != 1 || got.Total.ExtraUnprobed != 1 || got.Contexts["pkg"].SilentMiss != 1 || len(got.Contexts) != 2 {
		t.Errorf("calls = %+v %+v", got.Total, got.Contexts)
	}
	if len(j.NoTruth) != 1 || j.NoTruth[0] != "rust" || len(j.Languages) != 1 {
		t.Errorf("languages %v, no truth %v", j.Languages, j.NoTruth)
	}
	var b strings.Builder
	if err := WriteComboSummary(&b, j); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	// the contexts in the order of rivus-bench (call before pkg), silent_miss first
	if i, k := strings.Index(out, "| go | arg | call |"), strings.Index(out, "| go | arg | pkg | 1 | 1 |"); i < 0 || k < 0 || i > k {
		t.Errorf("the table of the flow rows:\n%s", out)
	}
	if !strings.Contains(out, "rust(arg): this rivus-bench has no truth for combos") || !strings.Contains(out, "| go | arg | **total** | 3 | 1 | 0 | 0 |") {
		t.Errorf("summary:\n%s", out)
	}
	// without the calls there is no table of them
	b.Reset()
	if err := WriteComboSummary(&b, countCombos(results, false)); err != nil || strings.Contains(b.String(), "### Calls") {
		t.Errorf("a table of the calls without them (%v):\n%s", err, b.String())
	}
}
