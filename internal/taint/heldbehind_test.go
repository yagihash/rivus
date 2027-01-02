package taint

import (
	"slices"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// An answer of heldBehindElem is kept while it is sure to be the one that would be found again, and no longer.
func TestHeldBehindElemKeepsAnswers(t *testing.T) {
	root := own(&sg.Value{Kind: sg.KParam})
	asked := Loc{root, "/ents/[0]/node/*/name"}
	slot := Loc{root, "/ents/[0]/node"}
	first, second := own(&sg.Value{Kind: sg.KGlobal, Name: "a"}), own(&sg.Value{Kind: sg.KGlobal, Name: "b"})
	want := []Loc{{first, "/name"}}
	both := []Loc{{first, "/name"}, {second, "/name"}}
	newState := func() *state {
		s := &state{
			eng: &Engine{opts: DefaultOptions(), prog: &sg.Program{}}, isGo: true,
			fn:        &sg.Func{ID: string(ir.FuncID("go:p.f"))},
			numbering: map[*sg.Value]int{root.V: 0}, locsFinal: true,
		}
		s.addAlias(slot, Loc{first, ""})
		return s
	}
	ask := func(t *testing.T, s *state, want []Loc) {
		t.Helper()
		if got := s.heldBehindElem(asked); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}

	t.Run("asked again", func(t *testing.T) {
		s := newState()
		ask(t, s, want)
		// A table that changes behind the back of the memo shows whether the answer is found again.
		s.addAlias(slot, Loc{second, ""})
		ask(t, s, want)
	})
	t.Run("the tables are made again", func(t *testing.T) {
		s := newState()
		ask(t, s, want)
		s.collectPtrStores()
		ask(t, s, nil)
	})
	t.Run("the tables are not whole yet", func(t *testing.T) {
		s := newState()
		s.locsFinal = false
		ask(t, s, want)
		s.addAlias(slot, Loc{second, ""})
		ask(t, s, both)
	})
	t.Run("past a limit", func(t *testing.T) {
		s := newState()
		s.limit = time.Now().Add(-time.Second)
		ask(t, s, nil)
		s.limit = time.Time{}
		ask(t, s, want)
	})
}
