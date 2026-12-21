package main

import (
	"bytes"
	"strings"
	"testing"
)

// Row.Approx: the uncertainty is there only through `x.m` (every method m of the fixture), and the class is the same as without the mark.
func TestApprox(t *testing.T) {
	src := writeFixture(t)
	for _, tc := range []struct {
		name   string
		row    Truth
		res    *Result
		class  Class
		approx bool
	}{
		{"method named by x.m", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, nil, []string{unc("x.(*T).m", "fixture.go")}), UncertainMiss, true},
		{"function named as an identifier", row("flow_call", true, false, 14, 7, 16, 2), result(t, src, nil, []string{unc("x.helper", "fixture.go")}), UncertainMiss, false},
		{"in the function itself", row("flow_plain", true, false, 7, 7, 8, 2), result(t, src, nil, []string{unc("x.flow_plain", "fixture.go")}), UncertainMiss, false},
		{"no uncertainty", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, nil, nil), SilentMiss, false},
		{"caveat of the finding itself", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, []string{findingU(28, 2, 28, 2, "k")}, nil), MatchCaveat, false},
		{"reported row: the uncertainty through x.m is not read", row("flow_method", true, false, 28, 2, 28, 2), result(t, src, []string{finding(28, 2, 28, 2)}, []string{unc("x.(*T).m", "fixture.go")}), Match, false},
		{"no source (Dart)", row("flow_method", true, false, 28, 2, 28, 2), result(t, nil, nil, []string{unc("x.flow_method", "fixture.go")}), UncertainMiss, false},
	} {
		rows := ClassifyAll("go", []Truth{tc.row}, tc.res)
		if rows[0].Approx != tc.approx {
			t.Errorf("%s: Approx %v, want %v", tc.name, rows[0].Approx, tc.approx)
		}
		if rows[0].Class != tc.class {
			t.Errorf("%s: %s, want %s", tc.name, rows[0].Class, tc.class)
		}
	}
}

// The marks are counted apart and are a part of the classes: the totals of the table do not change, and the notes say both approximations.
func TestWriteNotes(t *testing.T) {
	rows := []Row{
		{Lang: "go", Truth: Truth{Fixture: "a--v"}, Class: SilentMiss, LineOnly: true},
		{Lang: "go", Truth: Truth{Fixture: "a--v"}, Class: UncertainMiss, Approx: true},
		{Lang: "go", Truth: Truth{Fixture: "b--v"}, Class: SilentMiss},
	}
	ty := NewTally(rows)
	var a, b bytes.Buffer
	if err := WriteNotes(&a, ty); err != nil {
		t.Fatal(err)
	}
	if err := WriteNotes(&b, ty); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Error("not deterministic")
	}
	for _, w := range []string{"| go | 1 | 0 | 0 |", "| go | 0 | 1 | 0 |", "every method", "fewer"} {
		if !strings.Contains(a.String(), w) {
			t.Errorf("no %q in:\n%s", w, a.String())
		}
	}
	if n := NewTally(rows)["go"]["a"].Total() + NewTally(rows)["go"]["b"].Total(); n != 3 {
		t.Errorf("total %d, want 3", n)
	}
}
