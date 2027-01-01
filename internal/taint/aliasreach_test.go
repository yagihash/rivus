package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// A place is reached through an alias when a place at or above it is, and "[]" is above each cell of it; the strongest of
// what those places say counts.
func TestAliasedDstsReach(t *testing.T) {
	var root, other Root
	other.Idx = 1
	var a aliasedDsts
	a = a.add(Loc{root, "/a"}, aliasTold)
	a = a.add(Loc{root, "/a/b"}, aliasCounted)
	a = a.add(Loc{root, "/s/[]/x"}, aliasCounted)
	a = a.add(Loc{root, "/s/[1]"}, aliasTold)
	a = a.add(Loc{other, ""}, aliasTold)
	for _, c := range []struct {
		d    Loc
		want aliasReach
	}{
		{Loc{root, ""}, aliasNone},
		{Loc{root, "/a"}, aliasTold},
		{Loc{root, "/ab"}, aliasNone},
		{Loc{root, "/a/c/d"}, aliasTold},
		{Loc{root, "/a/b/c"}, aliasCounted},
		{Loc{root, "/s/[]"}, aliasNone},
		{Loc{root, "/s/[0]/x"}, aliasCounted},
		{Loc{root, "/s/[1]"}, aliasTold},
		{Loc{root, "/s/[1]/x"}, aliasCounted},
		{Loc{root, "/s/[0]/y"}, aliasNone},
		{Loc{other, "/anything"}, aliasTold},
	} {
		if got := a.reach(c.d); got != c.want {
			t.Errorf("reach(%q of root %d) = %d, want %d", c.d.Path, c.d.Root.Idx, got, c.want)
		}
	}
}

// reach answers from the prefixes of a path where it can, and must agree with pathCovers on every pair of places.
func TestAliasedDstsReachAgreesWithPathCovers(t *testing.T) {
	segs := []string{"a", "ab", "*", "[]", "[0]", "[=s:x]", "[k]", "[~]"}
	paths := []string{""}
	for from, n := 0, 0; n < 3; n++ {
		end := len(paths)
		for _, p := range paths[from:end] {
			for _, s := range segs {
				paths = append(paths, p+"/"+s)
			}
		}
		from = end
	}
	var root Root
	for _, l := range paths {
		a := aliasedDsts{Loc{root, l}: aliasTold}
		for _, d := range paths {
			if got, want := a.reach(Loc{root, d}) != aliasNone, pathCovers(l, d); got != want {
				t.Fatalf("the place %q reaches %q: %v, pathCovers says %v", l, d, got, want)
			}
		}
	}
}

// Many slots point to the same places: pointees says each once.
func TestPointeesSaysAPlaceOnce(t *testing.T) {
	var x, y Root
	x.Idx, y.Idx = 1, 2
	s := &state{eng: &Engine{prog: &sg.Program{}}, fn: &sg.Func{}}
	slots := []Loc{{x, "/p"}, {x, "/q"}}
	for _, slot := range slots {
		s.addAlias(slot, Loc{y, "/b"})
		s.addAlias(slot, Loc{y, "/a"})
	}
	want := []Loc{{y, "/a"}, {y, "/b"}}
	if got := s.pointees(slots); !slices.Equal(got, want) {
		t.Errorf("pointees = %v, want %v", got, want)
	}
}
