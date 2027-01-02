package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A true answer of addsNothing is given again without a look at the destinations, until something could make it false
// or the look would leave a trace that is not there yet.
func TestNothingToAddIsRemembered(t *testing.T) {
	t.Parallel()
	str := &sg.Value{Class: ir.ClassString}
	at := func(p string) Loc { return Loc{Root{str, -1}, p} }
	e := ParamElem(1, "/a")
	// the cells of /x and /y hold e with a hop from /old; a question comes from /new. /old and /new hold e under one guard
	from, old := ref{at("/new"), e}, ref{at("/old"), e}
	g := Guard{Func: "f"}
	g.k = g.computeKey()
	guarded := func() *why {
		w := &why{}
		w.setGuards([]Guard{g})
		return w
	}
	first, second := &sg.Instr{}, &sg.Instr{}
	for _, tc := range []struct {
		name string
		// the question comes from where the hops of the cells did: no chain is compared
		same   bool
		change func(s *state)
		// of the second question
		cutting bool
		mark    flowMark
		dsts    []Loc
		looked  bool
		nothing bool
		// what the look has to leave behind
		left func(s *state) bool
	}{
		{name: "the same question", nothing: true},
		{name: "the same destinations in another order", dsts: []Loc{at("/y"), at("/x")}, nothing: true},
		{name: "a cell begins to widen", same: true, looked: true, change: func(s *state) {
			for i := range maxCellElems {
				s.add(at("/y"), ParamElem(i+2, "/p"), &why{})
			}
		}},
		{name: "a chain loses its guards", looked: true, change: func(s *state) { s.add(from.Loc, e, &why{}) }},
		{name: "a chain loses its guards, none compared", same: true, nothing: true, change: func(s *state) { s.add(old.Loc, e, &why{}) }},
		{name: "another writer", looked: true, nothing: true, change: func(s *state) { s.order.cur = second }, left: func(s *state) bool {
			_, ok := s.order.cells[at("").Root].elems[elemKey{"/x", e}].by[second]
			return ok
		}},
		{name: "a place is cut", cutting: true, looked: true, nothing: true, left: func(s *state) bool { return s.lowered }},
		{name: "a lower mark", mark: markCut, looked: true, nothing: true, left: func(s *state) bool { return s.lowered }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, guarded: true}
			s.add(old.Loc, e, guarded())
			s.add(from.Loc, e, guarded())
			asked := from
			if tc.same {
				asked = old
			}
			for _, p := range []string{"/x", "/y"} {
				s.add(at(p), e, &why{from: &old})
			}
			s.order = &cellOrder{cells: map[Root]*cellWrites{at("").Root: {}}, cur: first}
			ask := func(dsts []Loc, m flowMark) (nothing, looked bool) {
				before := s.dstsChecked
				nothing = s.addsNothingTo(&dstList{locs: dsts}, e, asked, true, true, m)
				return nothing, s.dstsChecked != before
			}
			dsts := []Loc{at("/x"), at("/y")}
			if nothing, looked := ask(dsts, 0); !nothing || !looked {
				t.Fatalf("first question: nothing = %v, looked = %v", nothing, looked)
			}
			if tc.change != nil {
				tc.change(s)
			}
			s.cutting = tc.cutting
			if tc.dsts != nil {
				dsts = tc.dsts
			}
			if nothing, looked := ask(dsts, tc.mark); nothing != tc.nothing || looked != tc.looked {
				t.Errorf("second question: nothing = %v, looked = %v, want %v, %v", nothing, looked, tc.nothing, tc.looked)
			}
			if tc.left != nil && !tc.left(s) {
				t.Error("the second look left nothing behind")
			}
		})
	}
}
