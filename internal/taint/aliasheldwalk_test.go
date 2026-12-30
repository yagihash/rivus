package taint

import (
	"slices"
	"strconv"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// linkedObjects is a state whose n objects each point to every other one and, when holding, to the parameter.
func linkedObjects(n int, holding bool) (*state, []Root) {
	param := Root{V: &sg.Value{Kind: sg.KParam}}
	s := &state{eng: &Engine{opts: Options{K: 3}}, paramRoot: map[Root]int{param: 0}}
	objs := make([]Root, n)
	for i := range objs {
		objs[i] = Root{V: &sg.Value{Kind: sg.KResult, Name: "x" + strconv.Itoa(i)}}
	}
	for i, from := range objs {
		if holding {
			s.addAlias(Loc{from, "/o"}, Loc{param, ""})
		}
		for j, to := range objs {
			if i != j {
				s.addAlias(Loc{from, "/f" + strconv.Itoa(j)}, Loc{to, ""})
			}
		}
	}
	return s, objs
}

// The ways through objects that point at each other are exponential in their number: the walk is bounded by the objects and
// the entries a summary keeps, the nearest entries are kept, and what is left out is told.
func TestWalkOfObjectsThatPointAtEachOtherIsBounded(t *testing.T) {
	const n = 20
	s, objs := linkedObjects(n, true)
	var g heldGraph
	got := s.heldParams(&g, Loc{objs[0], ""}, "", objs[0])
	if len(got) != maxAliasOuts || !g.many {
		t.Errorf("entries=%d many=%v, want %d and true", len(got), g.many, maxAliasOuts)
	}
	if !slices.ContainsFunc(got, func(a AliasOut) bool { return a.Path == "/o" }) {
		t.Errorf("the nearest entry is left out: %v", got)
	}
	if g.walked > n*maxAliasOuts {
		t.Errorf("walked %d objects", g.walked)
	}
	var again heldGraph
	if !slices.Equal(got, s.heldParams(&again, Loc{objs[0], ""}, "", objs[0])) {
		t.Error("the entries differ between two walks")
	}
}

// Only the object that the walk starts at holds the parameter: every other one reaches it only back through that one, so no
// entry is found among them and only the visits bound the walk.
func TestWalkGoesIntoOneObjectABoundedNumberOfTimes(t *testing.T) {
	const n = 10 // small enough that a walk without the bound ends, with tens of thousands of objects walked
	s, objs := linkedObjects(n, false)
	s.addAlias(Loc{objs[0], "/o"}, Loc{paramOf(s), ""})
	var g heldGraph
	got := s.heldParams(&g, Loc{objs[0], ""}, "", objs[0])
	if len(got) != 1 || g.walked > n*maxAliasOuts || !g.many {
		t.Errorf("entries=%d walked=%d many=%v, want 1, at most %d, true", len(got), g.walked, g.many, n*maxAliasOuts)
	}
}

// paramOf is the parameter of a state of linkedObjects.
func paramOf(s *state) Root {
	for r := range s.paramRoot {
		return r
	}
	return Root{}
}

func TestWalkGoesIntoNoObjectThatCannotReachAParameter(t *testing.T) {
	s, objs := linkedObjects(20, false)
	var g heldGraph
	got := s.heldParams(&g, Loc{objs[0], ""}, "", objs[0])
	if len(got) != 0 || g.walked != 1 || g.many || g.deep {
		t.Errorf("entries=%d walked=%d many=%v deep=%v, want 0, 1, false, false", len(got), g.walked, g.many, g.deep)
	}
}
