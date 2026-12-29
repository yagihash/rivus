package main

import (
	"os"
	"path/filepath"
	"reflect"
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
