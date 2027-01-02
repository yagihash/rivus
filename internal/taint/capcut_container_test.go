package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// A write that no cut shortened, above a closure that a container holds (a "[]" step), adds to the container: it is not a write
// into the objects that the closures in it captured. Such a write into the closure of a field still is, and so is a cut one.
func TestCapCutMirrorUncutWriteToAContainerStaysOutOfWhatItsClosuresCaptured(t *testing.T) {
	const lambda = "package:p/f.dart#f"
	written := func(held []string, cutNames []string) int {
		holder, object := Root{V: &sg.Value{}}, Root{V: &sg.Value{}}
		capSlot := map[string]map[Loc]struct{}{capBase(lambda) + ":0": {Loc{Root: object}: {}}}
		cm := map[string]Set{}
		for _, p := range held {
			cm[p] = Set{RealElem(funcLabel, funcOrigin+lambda): nil}
		}
		s := &state{
			fn:       &sg.Func{ID: "package:p/g.dart#g"},
			eng:      &Engine{prog: &sg.Program{}},
			cells:    map[Root]map[string]Set{holder: cm},
			capAlias: capSlot,
			capMade:  capSlot,
		}
		s.traits = s.eng.aliasTraitsOf(s.fn)
		n := 0
		s.capCutMirror(Loc{Root: holder}, cutNames, func(Loc) { n++ })
		return n
	}
	for _, tc := range []struct {
		held     []string
		cutNames []string
		want     int
	}{
		{[]string{"/list/[]"}, nil, 0},
		{[]string{"/list/*/[]"}, nil, 0},
		{[]string{"/list/[]"}, []string{""}, 1},
		{[]string{"/field"}, nil, 1},
		// held by both: leaving out the container's cell does not leave out the field's
		{[]string{"/a/[]", "/field"}, nil, 1},
	} {
		if got := written(tc.held, tc.cutNames); got != tc.want {
			t.Errorf("closure held at %q, cut names %q: %d captured objects written to, want %d", tc.held, tc.cutNames, got, tc.want)
		}
	}
}
