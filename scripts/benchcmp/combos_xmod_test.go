package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func xmodSpec(dir string) *XmodSpec {
	return &XmodSpec{Dir: func(_, _ string) string { return dir }, Module: "app"}
}

// TestXmodPaths: a path that rivus prints is relative to the module it analysed (-C app) or absolute for the other one; both become the names of the truth.
func TestXmodPaths(t *testing.T) {
	dir := t.TempDir()
	x := xmodSpec(dir)
	for _, c := range []struct{ in, want string }{
		{"fixture.go", "app/fixture.go"},
		{filepath.Join(dir, "lib", "carrier", "carrier.go"), "lib/carrier/carrier.go"},
		{filepath.Join(dir, "app", "fixture.go"), "app/fixture.go"},
		{"/elsewhere/harness/rt/go/rt.go", "/elsewhere/harness/rt/go/rt.go"},
		{"", ""},
	} {
		if got := x.file("", "u", c.in); got != c.want {
			t.Errorf("file(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := x.loc("", "u", filepath.Join(dir, "lib", "carrier", "carrier.go")+":7:6"); got != "lib/carrier/carrier.go:7:6" {
		t.Errorf("loc = %q", got)
	}
	if got := x.loc("", "u", "fixture.go:16:2"); got != "app/fixture.go:16:2" {
		t.Errorf("loc = %q", got)
	}
	// the Rust workspace has no module: a path below it is as it is
	rust := &XmodSpec{Dir: x.Dir}
	if got := rust.file("", "u", "app/fixture.rs"); got != "app/fixture.rs" {
		t.Errorf("rust file = %q", got)
	}
	var none *XmodSpec
	if got := none.file("", "u", "fixture.go"); got != "fixture.go" {
		t.Errorf("nil spec changed a path: %q", got)
	}
}

func TestXmodNormalizeOutputs(t *testing.T) {
	dir := t.TempDir()
	x := xmodSpec(dir)
	lib := filepath.Join(dir, "lib", "carrier", "carrier.go")
	out, err := x.normalizeJSON("", "u", []byte(`{"findings":[{"source":{"position":{"file":"fixture.go","line":15,"column":16,"offset":327}},"sink":{"position":{"file":"`+lib+`","line":11,"column":6}}}],"summary":{"n":12345678901234567890}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"file":"app/fixture.go"`, `"file":"lib/carrier/carrier.go"`, `"offset":327`, `12345678901234567890`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the analysis lacks %s: %s", want, out)
		}
	}
	edges, err := x.normalizeEdges("", "u", []byte(`{"schema":"rivus.calls/1","site":"`+lib+`:7:32","caller":"c","kind":"static","callee":{"id":"i","decl":"fixture.go:5:6"}}`+"\n\n"+`{"schema":"rivus.calls/1","caller":"c","kind":"builtin","name":"b"}`+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(edges)), "\n"); len(lines) != 2 || !strings.Contains(lines[0], `"site":"lib/carrier/carrier.go:7:32"`) || !strings.Contains(lines[0], `"decl":"app/fixture.go:5:6"`) {
		t.Errorf("the edges: %s", edges)
	}
	if _, err := x.normalizeEdges("", "u", []byte("not json\n")); err == nil {
		t.Error("an unreadable line passed")
	}
}

func TestXmodUnitAndKeys(t *testing.T) {
	if xmodUnit("a", "xmod") != "a" || xmodUnit("a", "xwork") != "a@xwork" {
		t.Error("xmodUnit")
	}
	if k := (comboResult{Lang: "go", Dir: dirXmod}).Key(); k != "go:xmod" || keyDir(k) != "xmod" || baseLang(k) != "go" {
		t.Errorf("key of the other module: %q", k)
	}
	if got := comboRoot("b", "go", dirXmod); got != filepath.Join("b", "combos", "go", "xmod") {
		t.Errorf("comboRoot = %s", got)
	}
	if dirs, err := parseComboDirs("both"); err != nil || dirs != nil { // nil: every direction (runCombos)
		t.Errorf("-dir both: %v %v", dirs, err)
	}
	if dirs, err := parseComboDirs("xmod"); err != nil || len(dirs) != 1 || dirs[0] != dirXmod {
		t.Errorf("-dir xmod: %v %v", dirs, err)
	}
	sorted := []string{"xwork", "pkg", "xmod", "call"}
	sortCtxs(sorted)
	if strings.Join(sorted, ",") != "call,pkg,xmod,xwork" {
		t.Errorf("order of the contexts: %v", sorted)
	}
	// a language without combos/<lang>/xmod/truth has no ground truth in this direction
	for _, l := range []string{"go", "dart", "rust"} {
		if _, ok, err := comboLangDir(registry[l], t.TempDir(), t.TempDir(), dirXmod); ok || err != nil {
			t.Errorf("%s without a truth: ok %v, err %v", l, ok, err)
		}
	}
}

// TestLoadSourceXmod: the files are app/*.go and lib/<package>/*.go, named below the fixture, and pkg.f of a package of lib is a callee.
func TestLoadSourceXmod(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("app/fixture.go", "package main\n\nimport carrier \"xmodlib/carrier\"\n\nfunc flow__xmod() {\n\tcarrier.CtxXmodE(1)\n}\n")
	write("lib/carrier/carrier.go", "package carrier\n\nfunc CtxXmodE(v int) {}\n")
	s, err := LoadSourceXmod(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.files["app/fixture.go"] || !s.files["lib/carrier/carrier.go"] {
		t.Errorf("files: %v", s.files)
	}
	if got := s.Reach("flow__xmod"); !got["CtxXmodE"] {
		t.Errorf("the call into lib is not a callee: %v", got)
	}
	if got := s.startOf[Pos{File: "app/fixture.go", Line: 6, Col: 18}]; got.Line != 6 || got.File != "app/fixture.go" {
		t.Errorf("start of the call: %+v", got)
	}
}

// TestCheckCombosRatchetXmod: a job of the other module checks "<lang>:xmod" only, and the job of both directions fails when it is missing.
func TestCheckCombosRatchetXmod(t *testing.T) {
	base := CombosRatchetFile{"go": ComboLangBaseline{Contexts: map[string]ComboContextBaseline{"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 1}}, Calls: &ComboCallsBaseline{Edge: 1}}}},
		"go:xmod": ComboLangBaseline{Contexts: map[string]ComboContextBaseline{
			"xmod":  {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 5}}, Calls: &ComboCallsBaseline{Edge: 6}},
			"xwork": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 2}}, Calls: &ComboCallsBaseline{Edge: 3}},
		}}}
	now := measured(cloneCombos(t, base))
	xmodOnly := measured(CombosRatchetFile{"go:xmod": base["go:xmod"]})
	if got := checkCombosRatchetDir(base, xmodOnly, []string{"go"}, dirXmod); len(got) != 0 {
		t.Errorf("the other module alone failed: %v", got)
	}
	if got := checkCombosRatchetDir(base, now, []string{"go"}, "both"); len(got) != 0 {
		t.Errorf("both directions failed: %v", got)
	}
	if got := checkCombosRatchetDir(base, measured(CombosRatchetFile{"go": base["go"]}), []string{"go"}, "both"); len(got) == 0 {
		t.Error("a measurement without go:xmod passed in the job of every direction")
	}
	worse := cloneCombos(t, base)
	c := worse["go:xmod"].Contexts["xwork"]
	c.Flow = &ProgFlowBaseline{Baseline: Baseline{Match: 1}}
	worse["go:xmod"].Contexts["xwork"] = c
	delete(worse, "go")
	if got := strings.Join(checkCombosRatchetDir(base, measured(worse), []string{"go"}, dirXmod), "\n"); !strings.Contains(got, "go:xmod/xwork flow: match 2 -> 1 (worse)") {
		t.Errorf("the worse count is not named: %s", got)
	}
}

// TestComboFixtureXmodUnknownCtx: a row of a context that is neither xmod nor xwork is an error, not a row that is skipped and not counted.
func TestComboFixtureXmodUnknownCtx(t *testing.T) {
	bench := t.TempDir()
	truth := filepath.Join(comboRoot(bench, "go", dirXmod), "truth")
	if err := os.MkdirAll(truth, 0o755); err != nil {
		t.Fatal(err)
	}
	row := `{"fixture":"f","id":"a","func":"flow__x","flow":true,"type":"string","source":"f.go:1:1","sink":"f.go:2:2","ctx":"xother","combo":"c"}` + "\n"
	if err := os.WriteFile(filepath.Join(truth, "f.flow.jsonl"), []byte(row), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, _, _, err := comboFixture(Lang{Name: "go"}, "rivus", bench, "f", t.TempDir(), false, dirXmod)
	if err == nil || !strings.Contains(err.Error(), `"xother"`) {
		t.Fatalf("err = %v, want an error naming the context xother", err)
	}
}
