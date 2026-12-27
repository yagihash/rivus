package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A Dart package shows its API by a library of its own (testdata/dart/cases/exportalias: lib1.dart exports what lib/src/ declares), and
// the program names what it uses where it is declared. A rule written for the library that people import finds the same flows as the
// one written for the place of the declaration (a method of an exported class, an exported function, an exported class as the type of a
// parameter); what the library does not export (`hide`, a name left out of `show`) is not found through it, and the result says so.
// The fixture has no rules.yaml: each case gives its rules, rules-src.yaml with the declared places and rules-public.yaml with the
// library that lib1 shows.
func TestDartExportedNamesMeetTheDeclarations(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "exportalias")
	for _, c := range []struct {
		rules string
		want  map[string]bool // the functions of lib/app.dart that hold the sink of a finding
		un    int             // rows of summary.unmatched_rules
	}{
		{"rules-src.yaml", map[string]bool{"fromMethod": true, "fromParam": true}, 0},
		{"rules-public.yaml", map[string]bool{"fromMethod": true, "fromParam": true}, 0},
		{"rules-hidden.yaml", map[string]bool{}, 2},
	} {
		rep := fx.analyze(t, nil, "-rules", filepath.Join(fx.dir, c.rules), "-rules", rulesOf(filepath.Join(fx.dir, c.rules)))
		got := sinkFuncs(rep)
		if len(got) != len(c.want) {
			t.Errorf("%s: findings in %v, want %v", c.rules, got, c.want)
		}
		for name := range c.want {
			if !got[name] {
				t.Errorf("%s: no finding in %s (have %v)", c.rules, name, got)
			}
		}
		if n := len(rep.Summary.UnmatchedRules); n != c.un {
			t.Errorf("%s: unmatched_rules = %+v, want %d rows", c.rules, rep.Summary.UnmatchedRules, c.un)
		}
		for _, u := range rep.Summary.UnmatchedRules {
			if !strings.Contains(u.Symbol, "Secret") && !strings.Contains(u.Symbol, "notShown") {
				t.Errorf("%s: %+v should not be unmatched", c.rules, u)
			}
		}
	}
}
