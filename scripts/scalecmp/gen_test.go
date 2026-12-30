package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A shape without gen and lang is a goscalegen shape of Go, as before.
func TestDefaultGeneratorIsGoscalegen(t *testing.T) {
	c, err := loadConfig("shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Shapes {
		if s.Gen != genGoscalegen || s.Lang != "go" {
			t.Errorf("%s: gen=%s lang=%s", s.Name, s.Gen, s.Lang)
		}
		if strings.Join(s.rivusArgs(), " ") != strings.Join(rivusArgs, " ") {
			t.Errorf("%s: rivus args changed", s.Name)
		}
	}
}

func TestBenchShapeArgs(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"gen":"rivus-bench","lang":"dart","param":"n","steps":3,"gate":["adds_total"],"max_ratio":2.5,"fixed":{"per-file":100}},
	 "shapes":[{"name":"a","gen_shapes":"chain","base":50}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Shapes[0]
	if got := strings.Join(s.genArgs("d", 50), " "); got != "gen-scale -lang dart -shape chain -out d -n 50 -per-file 100" {
		t.Errorf("args %q", got)
	}
	if !strings.Contains(strings.Join(s.rivusArgs(), " "), "-lang dart") {
		t.Errorf("rivus args %v", s.rivusArgs())
	}
}

func TestGeneratorConfigErrors(t *testing.T) {
	for name, in := range map[string]string{
		"unknown gen":       `{"shapes":[{"name":"a","gen":"x","gen_shapes":"scc","param":"n","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
		"unknown lang":      `{"shapes":[{"name":"a","gen":"rivus-bench","lang":"cobol","gen_shapes":"scc","param":"n","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
		"goscalegen + dart": `{"shapes":[{"lang":"dart","name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
	} {
		if _, err := loadConfig(writeConfig(t, in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// The shipped Dart configuration: the six shapes of rivus-bench, each with a limit of its own for every gated count, and the sizes of 4N that
// converge (the limit of passes of rivus ends a measurement with exit code 4, which is not measured).
func TestShippedDartConfig(t *testing.T) {
	c, err := loadConfig("shapes-dart.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"chain": true, "scc": true, "callsites": true, "nest": true, "dispatch": true, "closure": true}
	for _, s := range c.Shapes {
		if s.Gen != genBench || s.Lang != "dart" || s.Param != "n" {
			t.Errorf("%s: gen=%s lang=%s param=%s", s.Name, s.Gen, s.Lang, s.Param)
		}
		delete(want, s.GenShapes)
		if len(s.Gate) == 0 {
			t.Errorf("%s gates nothing", s.Name)
		}
		for _, m := range s.Gate {
			if _, ok := s.Limits[m]; !ok {
				t.Errorf("%s: no limit of its own for %s", s.Name, m)
			}
		}
		if !contains(s.Gate, "summary_elems") || !contains(s.Gate, "summary_steps") {
			t.Errorf("%s does not gate the summary counts", s.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("shapes missing: %v", want)
	}
}

func TestPrepareDart(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"bench.dart", "u0000.dart", "flow.jsonl"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := prepareDart(dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"lib/bench.dart", "lib/u0000.dart", "flow.jsonl", "pubspec.yaml", "rules.yaml", ".dart_tool/package_config.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "bench.dart")); err == nil {
		t.Error("bench.dart was not moved to lib/")
	}
	// nothing generated is an error, not an empty package
	if err := prepareDart(t.TempDir()); err == nil {
		t.Error("no .dart file: no error")
	}
}

func TestLoadShapesSeveralFiles(t *testing.T) {
	a := writeConfig(t, `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`)
	b := writeConfig(t, `{"shapes":[{"name":"b","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`)
	all, err := loadShapes(a + "," + b)
	if err != nil || len(all) != 2 || all[0].Name != "a" || all[1].Name != "b" {
		t.Fatalf("shapes %v, err %v", all, err)
	}
	if _, err := loadShapes(a + "," + a); err == nil {
		t.Error("a name in two files: no error")
	}
	if _, err := loadShapes(","); err == nil {
		t.Error("no file: no error")
	}
}

func TestRustRivusArgs(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"gen":"rivus-bench","lang":"rust","param":"n","steps":3,"gate":["adds_total"],"max_ratio":2.5},
	 "shapes":[{"name":"a","gen_shapes":"chain","base":50}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Shapes[0]
	if got := strings.Join(s.genArgs("d", 50), " "); got != "gen-scale -lang rust -shape chain -out d -n 50" {
		t.Errorf("gen args %q", got)
	}
	got := strings.Join(s.rivusArgs(), " ")
	if !strings.Contains(got, "-lang rust") || strings.Contains(got, "numeric-taint") {
		t.Errorf("rivus args %q", got)
	}
}

func TestRustCrateName(t *testing.T) {
	dir := t.TempDir()
	if _, err := rustCrateName(dir); err == nil {
		t.Error("no Cargo.toml: no error")
	}
	manifest := "[package]\nname = \"scale-bench\"\nversion = \"0.0.0\"\n\n[[bin]]\nname = \"other\"\n"
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := rustCrateName(dir)
	if err != nil || got != "scale_bench" {
		t.Errorf("crate %q, err %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[workspace]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := rustCrateName(dir); err == nil {
		t.Error("no package name: no error")
	}
}

// The rules name the symbols of bench.rs of rivus-bench in the crate of the Cargo.toml; the graph targets are the same crate.
func TestRustRules(t *testing.T) {
	rules := fmt.Sprintf(rustRulesTmpl, "scalebench")
	for _, want := range []string{"function: scalebench::bench::source\n", "function: scalebench::bench::source_string\n", "function: scalebench::bench::sink\n", "function: scalebench::bench::sink_string\n"} {
		if !strings.Contains(rules, want) {
			t.Errorf("rules lack %q", want)
		}
	}
	for _, crate := range []string{"scalebench", "scale_bench"} {
		sink, from := rustGraphTargets(crate)
		if sink != crate+"::bench::sink_string" || from != crate+"::run::run_string" {
			t.Errorf("graph targets of %s: %q, %q", crate, sink, from)
		}
	}
}

// The shipped Rust configuration: the six shapes of rivus-bench, each gated count with a limit of its own (as for Dart).
func TestShippedRustConfig(t *testing.T) {
	c, err := loadConfig("shapes-rust.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"chain": true, "scc": true, "callsites": true, "nest": true, "dispatch": true, "closure": true}
	for _, s := range c.Shapes {
		if s.Gen != genBench || s.Lang != "rust" || s.Param != "n" {
			t.Errorf("%s: gen=%s lang=%s param=%s", s.Name, s.Gen, s.Lang, s.Param)
		}
		delete(want, s.GenShapes)
		for _, m := range s.Gate {
			if _, ok := s.Limits[m]; !ok {
				t.Errorf("%s: no limit of its own for %s", s.Name, m)
			}
		}
		if !contains(s.Gate, "summary_elems") || !contains(s.Gate, "summary_steps") {
			t.Errorf("%s does not gate the summary counts", s.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("shapes missing: %v", want)
	}
}

// The heavy shapes (shapes-heavy*.json) are the wide, wrap, stacked (wrap with -wrap-arg wide), bigdep, recvswap, ctxscc, treewalk, hooks and twice shapes of gen-scale (and, for Go,
// adapters, unwind, tables and funnel with their library in a dependency, and the sentinel shape of goscalegen).
func TestHeavyShapesConfigs(t *testing.T) {
	for file, lang := range map[string]string{"shapes-heavy.json": "go", "shapes-heavy-dart.json": "dart"} {
		c, err := loadConfig(file)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		want := map[string]bool{"wide": true, "wrap": true, "wrap wide": true, "bigdep": true, "recvswap": true, "ctxscc": true, "treewalk": true, "hooks": true, "twice": true, "wrapdep": true}
		if lang == "go" { // the library of these shapes in a dependency
			for _, shape := range []string{"adapters", "unwind", "tables", "funnel"} {
				want[shape+" dep"] = true
			}
			want["sentinel"] = true
		}
		for _, s := range c.Shapes {
			gen := genBench
			if s.GenShapes == "sentinel" { // rivus-bench has no such shape
				gen = genGoscalegen
			}
			if s.Gen != gen || s.Lang != lang {
				t.Errorf("%s: gen=%s lang=%s", s.Name, s.Gen, s.Lang)
			}
			delete(want, strings.TrimSpace(s.GenShapes+" "+string(s.Fixed["wrap-arg"])+string(s.Fixed[placeFlag])))
		}
		if len(want) > 0 {
			t.Errorf("%s: shapes missing: %v", file, want)
		}
	}
}

// The shapes that are only measured by hand (shapes-manual*.json) can be chosen by name, and are not in the watch.
func TestManualShapesConfigs(t *testing.T) {
	for file, lang := range map[string]string{"shapes-manual.json": "go", "shapes-manual-dart.json": "dart"} {
		c, err := loadConfig(file)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		got := []string{}
		for _, s := range c.Shapes {
			if s.Gen != genBench || s.Lang != lang {
				t.Errorf("%s: gen=%s lang=%s", s.Name, s.Gen, s.Lang)
			}
			got = append(got, strings.Join(s.genArgs("d", s.Base), " "))
		}
		want := []string{
			"gen-scale -lang " + lang + " -shape recclosure -out d -n 3 -fields 1",
			"gen-scale -lang " + lang + " -shape recclosure -out d -fields 1 -n 3",
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", file, got, want)
		}
	}
}

func TestStringFlag(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"gen":"rivus-bench","steps":2,"param":"n"},
	 "shapes":[{"name":"a","gen_shapes":"wrap","base":10,"fixed":{"wrap-arg":"wide","levels":4}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(c.Shapes[0].genArgs("d", 20), " "); got != "gen-scale -lang go -shape wrap -out d -n 20 -levels 4 -wrap-arg wide" {
		t.Errorf("args %q", got)
	}
	for _, v := range []string{`1.5`, `""`, `"-x"`, `true`} {
		if _, err := loadConfig(writeConfig(t, `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"fixed":{"k":`+v+`}}]}`)); err == nil {
			t.Errorf("fixed %s: no error", v)
		}
	}
}

// Only the bigdep shape of Go reads a dependency: its library is a second module.
func TestBigdepReadsTheLibrary(t *testing.T) {
	for _, c := range []struct {
		s    Shape
		deps string
	}{
		{Shape{Gen: genBench, Lang: "go", GenShapes: "bigdep"}, "-dep-dir biglib"},
		{Shape{Gen: genBench, Lang: "go", GenShapes: "wide"}, "-no-deps"},
		{Shape{Gen: genBench, Lang: "dart", GenShapes: "bigdep"}, "-no-deps"},
	} {
		if got := strings.Join(c.s.rivusArgs(), " "); !strings.Contains(got, c.deps) {
			t.Errorf("%s %s: %q lacks %q", c.s.Lang, c.s.GenShapes, got, c.deps)
		}
	}
	if !strings.Contains(strings.Join(rivusArgs, " "), "-no-deps") {
		t.Error("the arguments of the other Go shapes changed")
	}
}

// A path package of gen-scale (bigdep) is a dependency of the prepared package, so that its imports resolve.
func TestPrepareDartBiglib(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "biglib", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bench.dart"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := prepareDart(dir); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"pubspec.yaml": "path: biglib", ".dart_tool/package_config.json": `"rootUri": "../biglib"`} {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s lacks %q (%v): %s", file, want, err, b)
		}
	}
}

func TestPrepareGo(t *testing.T) {
	dir := t.TempDir()
	if err := prepareGo(dir); err == nil {
		t.Error("no go.mod: no error")
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module scalebench\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := prepareGo(dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "rules.yaml")); err != nil || !strings.Contains(string(b), "function: scalebench.sinkString\n") {
		t.Errorf("rules.yaml (%v): %s", err, b)
	}
}
