package taint

import (
	"testing"
	"unsafe"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The memory of a reason is used for the next one only when nothing is left that points into it: not the reason that a
// cell keeps, and not a copy of it with a note.
func TestReleaseTakesBackOnlyWhatNoCellKeeps(t *testing.T) {
	first, second := Loc{Path: "/first"}, Loc{Path: "/second"}
	for name, tc := range map[string]struct {
		keep  func(s *state, w *why) *why // what a cell keeps (nil: none does)
		reuse bool
	}{
		"not kept": {keep: func(*state, *why) *why { return nil }, reuse: true},
		"kept":     {keep: func(s *state, w *why) *why { return s.keepHop(w, nil) }},
		// it has its own origin, so the memory of the reason it was copied from is free
		"a copy for an element is kept": {keep: func(s *state, w *why) *why { return s.keepHop(s.elemWriteHops(w, ir.Pos{}).plain, nil) }, reuse: true},
		"a copy is kept":                {keep: func(s *state, w *why) *why { return s.keepHop(w, &aliasHop{plain: w, pos: ir.Pos{}}) }},
	} {
		t.Run(name, func(t *testing.T) {
			s := &state{eng: &Engine{opts: DefaultOptions()}, fn: &sg.Func{ID: "p.f"}}
			x := s.newHop("first", first, Elem{})
			kept := tc.keep(s, &x.w)
			s.release(x)
			y := s.newHop("second", second, Elem{})
			if reused := x == y; reused != tc.reuse {
				t.Errorf("memory reused: %v, want %v", reused, tc.reuse)
			}
			if kept != nil && kept.from.Loc != first {
				t.Errorf("the kept reason came from %v, want %v", kept.from.Loc, first)
			}
		})
	}
}

// What a released reason had that few have is not in the next one, which uses the same memory.
func TestReleasedRareIsEmptyForTheNextHop(t *testing.T) {
	s := &state{fn: &sg.Func{ID: "p.f"}}
	x := s.newHop("first", Loc{Path: "/first"}, Elem{})
	s.ownRare(&x.w)
	x.w.markUnguarded()
	rare := x.w.rare
	s.release(x)
	y := s.newHop("second", Loc{Path: "/second"}, Elem{})
	s.ownRare(&y.w)
	if y.w.rare != rare {
		t.Fatal("the memory of the released hop's rare part was not used again")
	}
	if y.w.unguarded() {
		t.Error("the next hop is unguarded, as the released one was")
	}
}

// keepHop marks a field that fits in the padding: a reason is made millions of times, and must not grow with it.
func TestWhySize(t *testing.T) {
	if got := unsafe.Sizeof(why{}); got > 80 {
		t.Errorf("why is %d bytes, more than its size class of 80", got)
	}
}
