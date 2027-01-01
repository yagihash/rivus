package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// `add` and the two look-aheads that avoid making a reason (`plainExists`, `addsNothing`) decide from
// the same `targetOf`. Whatever the look-aheads call "nothing to add", `add` must not change
// anything.
func TestAddAndItsLookAheadsAgree(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	num := &sg.Value{Class: ir.ClassNumber}
	real1 := RealElem("user_input", "site-1")
	wide := ParamElem(1, "/a/b")
	deep := strings.Repeat("/f", DefaultOptions().K+2)

	// the place that the added hop comes from: add and the look-aheads are given the same one
	src := Loc{Root{str, -1}, "/src"}
	type scene struct {
		name  string
		root  Root
		path  string
		e     Elem
		setup func(s *state, l Loc)
	}
	plainAt := func(s *state, l Loc, e Elem) {
		cm := s.cellsOf(l.Root)
		p, _ := pathTruncFree(l.Path, s.eng.opts.K, maxElemSegs)
		if cm[p] == nil {
			cm[p] = Set{}
		}
		cm[p][e] = &why{}
		if e.Kind == Param {
			if s.paramElems == nil {
				s.paramElems = map[Loc]*int32{}
			}
			if s.paramElems[Loc{l.Root, p}] == nil {
				s.paramElems[Loc{l.Root, p}] = new(int32)
			}
			*s.paramElems[Loc{l.Root, p}]++
		}
	}
	scenes := []scene{
		{"fresh cell", Root{str, -1}, "", real1, func(s *state, l Loc) {}},
		{"a plain element is there", Root{str, -1}, "/x", real1, func(s *state, l Loc) { plainAt(s, l, real1) }},
		{"an element with other guards", Root{str, -1}, "/x", real1, func(s *state, l Loc) {
			plainAt(s, l, real1)
			s.cells[l.Root]["/x"][real1].mk().guards = []Guard{{}}
		}},
		{"a number is left out", Root{num, -1}, "", real1, func(s *state, l Loc) {}},
		{"a number below a path is not", Root{num, -1}, "/x", real1, func(s *state, l Loc) {}},
		{"a path cut at K, the element is there", Root{str, -1}, deep, real1, func(s *state, l Loc) { plainAt(s, l, real1) }},
		{"a path cut at K, nothing there", Root{str, -1}, deep, real1, func(s *state, l Loc) {}},
		{"the element came from a hop whose chain has guards", Root{str, -1}, "/x", real1, func(s *state, l Loc) {
			other := Loc{Root{str, -1}, "/other"}
			plainAt(s, other, real1)
			s.cells[other.Root][other.Path][real1].mk().guards = []Guard{{}}
			plainAt(s, l, real1)
			s.cells[l.Root][l.Path][real1].from = &ref{other, real1}
		}},
		{"the hop that would come has guards up its chain", Root{str, -1}, "/x", real1, func(s *state, l Loc) {
			plainAt(s, l, real1)
			plainAt(s, src, real1)
			s.cells[src.Root][src.Path][real1].mk().guards = []Guard{{}}
		}},
		{"a cell that is full widens", Root{str, -1}, "/x", wide, func(s *state, l Loc) {
			for i := 0; i <= maxCellElems; i++ {
				plainAt(s, l, ParamElem(i+2, "/p"))
			}
			plainAt(s, l, ParamElem(1, ""))
		}},
		{"a full cell, widened element is there", Root{str, -1}, "/x", wide, func(s *state, l Loc) {
			for i := 0; i <= maxCellElems; i++ {
				plainAt(s, l, ParamElem(i+2, "/p"))
			}
		}},
	}
	for _, sc := range scenes {
		t.Run(sc.name, func(t *testing.T) {
			l := Loc{sc.root, sc.path}
			from := ref{src, sc.e}
			fresh := func() *state {
				s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, guarded: true}
				sc.setup(s, l)
				return s
			}
			// what add leaves: the flags it sets, and whether it puts anything
			a := fresh()
			a.add(l, sc.e, &why{from: &from})

			// addsNothing records the cut and the widening itself, for what it leaves to add: then the
			// state is what add would have left
			s := fresh()
			adds, changed := s.adds, s.changed
			nothing := s.addsNothing(s.placeAll([]Loc{l}), sc.e, from, true, true, 0)
			exists := s.plainExists(l, sc.e, from, true, 0)
			if nothing && (a.adds != adds || a.changed != changed || a.truncated != s.truncated || a.widened != s.widened || a.guardEpoch != s.guardEpoch) {
				t.Errorf("addsNothing says nothing to add, but add changed the state (adds %v, flags %v %v against %v %v, guards %v)", a.adds != adds, a.truncated, a.widened, s.truncated, s.widened, a.guardEpoch != s.guardEpoch)
			}
			if exists && (a.adds != adds || a.guardEpoch != s.guardEpoch) {
				t.Errorf("plainExists says the element is there, but add put it or changed its guards")
			}
			// the numeric root is the one place where add has something to say that puts nothing
			if sc.root.V == num && sc.path == "" && (nothing != true || exists) {
				t.Errorf("numeric: addsNothing=%v plainExists=%v", nothing, exists)
			}
		})
	}
}
