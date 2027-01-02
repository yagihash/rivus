package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The memos of the walks of the chains are good for one guardEpoch: it has to move when the guards that a chain gives
// change, and it does not move when they stay, however often the element comes again.
func TestGuardEpochMovesWithTheGuards(t *testing.T) {
	t.Parallel()
	holds := func(ids ...string) Guard {
		g := Guard{Cond: "c", Params: []int{0}, disp: &dispatchSpec{env: "e", ids: ids}}
		g.k = g.computeKey()
		return g
	}
	plain := func(cond string) Guard {
		g := Guard{Func: cond}
		g.k = g.computeKey()
		return g
	}
	hop := func(g Guard) *why {
		w := &why{}
		w.setGuards([]Guard{g})
		return w
	}
	for _, tc := range []struct {
		name  string
		first Guard
		// the hops that the element comes by after the first, and whether each changes what its chain gives
		again []Guard
		moves []bool
	}{
		{"the same guards", plain("a"), []Guard{plain("a")}, []bool{false}},
		{"other guards, then any", plain("a"), []Guard{plain("b"), plain("b"), plain("c")}, []bool{true, false, false}},
		{"functions that are joined", holds("f"), []Guard{holds("g"), holds("g"), holds("f"), holds("h")}, []bool{true, false, false, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := Loc{Root{&sg.Value{Class: ir.ClassString}, -1}, "/x"}
			e := Elem{Kind: Real}
			s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, guarded: true}
			s.add(l, e, hop(tc.first))
			chain := func() string {
				gs, _ := s.guardsOfChain(l, e)
				var keys []string
				for _, g := range gs {
					keys = append(keys, g.key())
				}
				return strings.Join(keys, " ")
			}
			for i, g := range tc.again {
				before, epoch := chain(), s.guardEpoch
				s.add(l, e, hop(g))
				if got := s.guardEpoch != epoch; got != tc.moves[i] {
					t.Errorf("hop %d: epoch moved = %v, want %v", i+1, got, tc.moves[i])
				}
				if got := chain() != before; got != tc.moves[i] {
					t.Errorf("hop %d: the guards of the chain changed = %v, want %v", i+1, got, tc.moves[i])
				}
			}
		})
	}
}
