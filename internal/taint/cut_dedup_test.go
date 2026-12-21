package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A path cut at K, or a cell that widens, is judged by the chains of the hops like any other cell: an element that is
// there with a plain hop that came through a guarded chain is not "added already" for a hop that comes through an
// unguarded one, and add marks the hop.
func TestAddsNothingComparesChainsOfACutTarget(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	real1 := RealElem("user_input", "site-1")
	wide := ParamElem(1, "/a/b")
	deep := strings.Repeat("/f", DefaultOptions().K+2)
	full := func(s *state, l Loc) {
		for i := 0; i <= maxCellElems; i++ {
			s.cellsOf(l.Root)["/x"] = withElem(s.cellsOf(l.Root)["/x"], ParamElem(i+2, "/p"))
		}
	}
	scenes := []struct {
		name  string
		path  string
		e     Elem
		setup func(s *state, l Loc)
	}{
		{"a path cut at K", deep, real1, func(s *state, l Loc) {}},
		{"a cell that widens", "/x", wide, full},
	}
	for _, sc := range scenes {
		for _, sameChain := range []bool{false, true} {
			name := sc.name + ", other chain"
			if sameChain {
				name = sc.name + ", same chain"
			}
			t.Run(name, func(t *testing.T) {
				l := Loc{Root{str, -1}, sc.path}
				oldSrc := ref{Loc{Root{str, -1}, "/old"}, sc.e}
				newSrc := ref{Loc{Root{str, -1}, "/new"}, sc.e}
				s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, guarded: true}
				sc.setup(s, l)
				tg := s.targetOf(l, sc.e, true)
				guardedSrc := &why{}
				guardedSrc.mk().guards = []Guard{{}}
				s.cellsOf(oldSrc.Loc.Root)[oldSrc.Loc.Path] = Set{sc.e: guardedSrc}
				if sameChain {
					newSrc = oldSrc
				} else {
					s.cellsOf(newSrc.Loc.Root)[newSrc.Loc.Path] = Set{sc.e: &why{}}
				}
				old := &why{from: &oldSrc}
				tg.set[tg.e] = old
				s.guardEpoch++
				epoch := s.guardEpoch
				nothing := s.addsNothing([]Loc{l}, sc.e, newSrc, true, true)
				if nothing != sameChain {
					t.Fatalf("addsNothing = %v, want %v", nothing, sameChain)
				}
				s.add(l, sc.e, &why{from: &newSrc})
				if marked := s.guardEpoch != epoch; marked == sameChain {
					t.Errorf("add marked the hop = %v, but addsNothing said nothing to add = %v", marked, nothing)
				}
			})
		}
	}
}

func withElem(set Set, e Elem) Set {
	if set == nil {
		set = Set{}
	}
	set[e] = &why{}
	return set
}
