package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// A run on Go code takes the rows of the Go files and lists every built-in set; a flag or a user's file of another
// language brings that language in, and an error of a user's file is said as with all the files.
func TestRulesOfTheLanguagesOfTheRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("go.mod", "module ex\n\ngo 1.27\n")
	dart := write("dart.yaml", "model: ex/d\nlanguage: dart\nentries:\n  - function: package:zz/zz.dart#run\n    used_as: [{label: process.arguments, at: arg0}]\n")
	bad := write("bad.yaml", "model: ex/b\nlanguage: go\nentries:\n  - function: ex.f\n    used_as: [{label: no.such, at: arg0}]\n")

	load := func(narrow bool, refs ...string) (names []string, dartRows int, err error) {
		o := &analyzeFlags(newFlagSet("analyze", 0)).o
		o.dir, o.rules = dir, refs
		if narrow {
			o.scope = o.codeScope()
		}
		rules, err := o.loadRulesBeforeRead()
		if err != nil {
			return nil, 0, err
		}
		for _, rs := range rules.Sets {
			names = append(names, rs.Name)
			if rs.Origin == "builtin:dart-io.yaml" {
				dartRows = len(rs.Sources) + len(rs.Sinks) + len(rs.Propagators)
			}
		}
		return names, dartRows, nil
	}
	for name, c := range map[string]struct {
		refs []string
		dart bool
	}{
		"Go code alone":       {nil, false},
		"a Dart model file":   {[]string{dart}, true},
		"a Dart pack by flag": {[]string{"builtin:dart/dio"}, true},
	} {
		got, rows, err := load(true, c.refs...)
		if err != nil {
			t.Fatal(err)
		}
		want, _, err := load(false, c.refs...)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: sets %v, want %v", name, got, want)
		}
		if (rows > 0) != c.dart {
			t.Errorf("%s: %d rows of a Dart file", name, rows)
		}
	}
	_, _, got := load(true, bad)
	_, _, want := load(false, bad)
	if got == nil || want == nil || got.Error() != want.Error() {
		t.Errorf("error %v, want %v", got, want)
	}
}

// A flag that names a pack without its language names those of every language, which a run on Go code loads and leaves
// out as a reading of every file does.
func TestPackNamesOfEveryLanguage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module ex\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	options := func(narrow bool) *analyzeOpts {
		o := &analyzeFlags(newFlagSet("analyze", 0)).o
		o.dir = dir
		if narrow {
			o.scope = o.codeScope()
		}
		return o
	}
	loaded := func(narrow bool, name string) (out []string) {
		o := options(narrow)
		o.rules = []string{"builtin:" + name}
		if _, err := o.loadRulesBeforeRead(); err != nil {
			t.Fatal(err)
		}
		sel, err := o.selectPacks(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range sel.Summary.Loaded {
			out = append(out, l.Pack)
		}
		return out
	}
	excluded := func(narrow bool, name string) []string {
		o := options(narrow)
		o.rulesExclude = []string{name}
		if _, err := o.loadRulesBeforeRead(); err != nil {
			t.Fatal(err)
		}
		refs, err := excludedPacks(o.scope, o.rulesExclude)
		if err != nil {
			t.Fatal(err)
		}
		return refs
	}
	for _, name := range []string{"grpc", "gcp"} {
		if got, want := loaded(true, name), loaded(false, name); len(want) < 2 || !slices.Equal(got, want) {
			t.Errorf("%s: loaded %v, want %v", name, got, want)
		}
		if got, want := excluded(true, name), excluded(false, name); len(want) < 2 || !slices.Equal(got, want) {
			t.Errorf("%s: excluded %v, want %v", name, got, want)
		}
	}
}

// codeScope goes by -lang and the directory before resolveLanguages does: it has to hold every language that the run then
// reads, or that language is read without its shipped rows.
func TestCodeScopeHoldsTheLanguagesRead(t *testing.T) {
	t.Setenv("RIVUS_UNSAFE_HOST_EXEC", "") // with it, "auto" does not read a Rust project
	markers := []string{"go.mod", "go.work", "pubspec.yaml", "Cargo.toml"}
	dirs := [][]string{nil, markers}
	for _, m := range markers {
		dirs = append(dirs, []string{m})
	}
	options := func(files []string, lang string) *analyzeOpts {
		o := &analyzeFlags(newFlagSet("analyze", 0)).o
		o.dir, o.lang, o.yes = t.TempDir(), lang, true
		o.sandboxCheck, o.installCheck = func() error { return nil }, func() error { return nil }
		for _, f := range files {
			if err := os.WriteFile(filepath.Join(o.dir, f), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return o
	}
	for _, files := range dirs {
		for _, lang := range []string{"", "auto", "go", "dart,rust", "go, dart"} {
			o := options(files, lang)
			scope := o.codeScope()
			read, err := o.resolveLanguages()
			if err != nil {
				t.Fatalf("%v, -lang %q: %v", files, lang, err)
			}
			for _, l := range read {
				if !scope.Has(l) {
					t.Errorf("%v, -lang %q: %s is read and not in the scope %d", files, lang, l, scope)
				}
			}
		}
	}
	if options([]string{"go.mod"}, "").codeScope().Has("dart") {
		t.Error("the scope of a Go module holds Dart")
	}
}
