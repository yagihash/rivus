package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A Dart write whose destination the analysis cannot tell has a note (testdata/dart/cases/lostdest): the lines marked
// @note are those of the notes, no other line has one, and each line marked @found is the source of a finding.
func TestDartUnknownDestinationNotes(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "lostdest")
	marks := map[string][]int{}
	for i, l := range strings.Split(fx.read(t, "lostdest.dart"), "\n") {
		if _, mark, ok := strings.Cut(l, "// @"); ok && !strings.HasPrefix(l, "//") {
			marks[mark] = append(marks[mark], i+1)
		}
	}
	rep := fx.analyze(t, nil)
	noted, found := map[int]bool{}, map[int]bool{}
	for _, u := range rep.Uncertainties {
		if strings.Contains(u.Detail, "through a reference taken from") {
			noted[u.Position.Line] = true
		}
	}
	for _, f := range rep.Findings {
		found[f.Source.Position.Line] = true
	}
	if got := slices.Sorted(maps.Keys(noted)); len(marks["note"]) < 6 || !slices.Equal(got, marks["note"]) {
		t.Errorf("notes on lines %v, want %v", got, marks["note"])
	}
	for _, l := range marks["found"] {
		if !found[l] {
			t.Errorf("line %d: no finding", l)
		}
	}
}
