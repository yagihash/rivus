package taint

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A copy looks once at the elements that it cannot tell apart where they land. Each case here has two that differ in
// one thing only, and both must be looked at.
func TestCopyLooksAtWhatDiffers(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	num := &sg.Value{Class: ir.ClassNumber}
	src := Root{str, -1}
	dst := Root{str, 0}
	// cut: a destination below the depth limit, so that the cells below it are one
	const cut = "/u/v/w"
	x, y := ParamElem(1, "/p"), ParamElem(1, "/q")
	real1 := RealElem("user_input", "site-1")
	typedA, typedB := real1, real1
	typedA.path, typedB.path = intern("pkg.A"), intern("pkg.B")

	fresh := func() *state {
		return &state{eng: &Engine{opts: DefaultOptions()}, fn: &sg.Func{ID: "p.f"}, cells: map[Root]map[string]Set{}}
	}
	// many puts enough elements below path that the answer of a read of it is worth numbering
	many := func(s *state, path string) {
		for i := range copyMin {
			s.add(Loc{src, path + "/many"}, ParamElem(2, fmt.Sprintf("/m%d", i)), &why{})
		}
	}
	hop := func(f found) *why { return &why{from: &ref{f.Cell, f.Orig}} }
	put := func(s *state, path string, e Elem) { s.add(Loc{src, path}, e, &why{}) }
	guard := []Guard{{Func: "p.f", Cond: "a"}}
	guarded := func(s *state, path string, e Elem) {
		s.guarded = true
		s.cells[src][path][e].mk().guards = guard
		s.guardEpoch++
	}
	at := func(s *state, path string, e Elem) bool { _, ok := s.cells[dst][path][e]; return ok }
	chain := func(t *testing.T, s *state, path string, e Elem) []Guard {
		t.Helper()
		if !at(s, path, e) {
			t.Fatalf("%q does not hold the element", path)
		}
		gs, _ := s.guardsOfChain(Loc{dst, path}, e)
		return gs
	}

	t.Run("two cells of the destination", func(t *testing.T) {
		s := fresh()
		put(s, "/a", x)
		put(s, "/b", x)
		many(s, "/f")
		s.copyLoc(Loc{src, ""}, Loc{dst, ""}, hop)
		if !at(s, "/a", x) || !at(s, "/b", x) {
			t.Errorf("/a %v /b %v, want both", at(s, "/a", x), at(s, "/b", x))
		}
	})

	t.Run("two elements", func(t *testing.T) {
		s := fresh()
		put(s, "/a", x)
		put(s, "/b", y)
		many(s, "/f")
		s.copyLoc(Loc{src, ""}, Loc{dst, cut}, hop)
		if !at(s, cut, x) || !at(s, cut, y) {
			t.Errorf("x %v y %v, want both", at(s, cut, x), at(s, cut, y))
		}
	})

	t.Run("two marks", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		s.marks.set(ref{Loc{src, "/s"}, real1}, markWidened)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, ""}, func(f found) *why {
			w := hop(f)
			w.mark = s.markOf(f)
			return w
		})
		if m := s.marks.get(ref{Loc{dst, ""}, real1}); m != 0 {
			t.Errorf("mark %v, want none: the element also came without one", m)
		}
	})

	t.Run("two chains of guards", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		guarded(s, "/s", real1)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, ""}, hop)
		if gs := chain(t, s, "", real1); len(gs) != 0 {
			t.Errorf("guards %v, want none: the element also came without one", gs)
		}
	})

	t.Run("a chain that changes while the copy goes on", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		guarded(s, "/s", real1)
		guarded(s, "/s/t", real1)
		changed := false
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, ""}, func(f found) *why {
			if !changed && f.E == real1 {
				changed = true
				s.cells[src]["/s/t"][real1].mk().guards = nil
				s.guardEpoch++
			}
			return hop(f)
		})
		if gs := chain(t, s, "", real1); len(gs) != 0 {
			t.Errorf("guards %v, want none: the second came without one", gs)
		}
	})

	t.Run("a mark that gets lower while the copy goes on", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		s.marks.set(ref{Loc{src, "/s"}, real1}, markWidened)
		s.marks.set(ref{Loc{src, "/s/t"}, real1}, markWidened)
		lowered := false
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, ""}, func(f found) *why {
			if !lowered && f.E == real1 {
				lowered = true
				s.lowerMark(ref{Loc{src, "/s/t"}, real1}, 0)
			}
			w := hop(f)
			w.mark = s.markOf(f)
			return w
		})
		if m := s.marks.get(ref{Loc{dst, ""}, real1}); m != 0 {
			t.Errorf("mark %v, want none", m)
		}
	})

	t.Run("a mark that got lower since the last copy", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		s.marks.set(ref{Loc{src, "/s"}, real1}, markWidened)
		s.marks.set(ref{Loc{src, "/s/t"}, real1}, markWidened)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, "/one"}, hop)
		s.lowerMark(ref{Loc{src, "/s/t"}, real1}, 0)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, "/two"}, hop)
		if m := s.marks.get(ref{Loc{dst, "/two"}, real1}); m != 0 {
			t.Errorf("mark %v, want none", m)
		}
	})

	t.Run("a cell that starts to widen", func(t *testing.T) {
		s := fresh()
		put(s, "/a", x)
		for i := range maxCellElems {
			put(s, "/a", ParamElem(1, fmt.Sprintf("/from%d", i)))
		}
		put(s, "/b", x)
		s.copyLoc(Loc{src, ""}, Loc{dst, cut}, hop)
		if !at(s, cut, ParamElem(1, "")) {
			t.Error("the cell does not hold the whole of the parameter")
		}
	})

	// both become the whole of the parameter, which does not carry the captured value of the second; under a condition
	// the second is written though the element is there, and says so
	t.Run("a captured part that the widening drops", func(t *testing.T) {
		s := fresh()
		s.guarded = true
		for i := range maxCellElems + 1 {
			s.add(Loc{dst, cut}, ParamElem(1, fmt.Sprintf("/had%d", i)), &why{})
		}
		put(s, "/a", x)
		put(s, "/b", ParamElem(1, "/cap:0"))
		many(s, "/f")
		s.copyLoc(Loc{src, ""}, Loc{dst, cut}, func(f found) *why {
			w := hop(f)
			w.mk().guards = guard
			return w
		})
		if !s.capMerged {
			t.Error("the copy did not say that a captured part was dropped")
		}
	})

	t.Run("each try of a number", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		s.copyLoc(Loc{src, "/s/t"}, Loc{Root{num, -1}, ""}, hop)
		if s.numericCount != 2 {
			t.Errorf("numeric_stops %d, want 2", s.numericCount)
		}
	})

	// one answer of collect, copied in two ways
	for _, c := range []struct {
		name string
		a, b Elem
		set  func(s *state, on bool)
	}{
		{"types are forgotten by one copy only", typedA, typedB, func(s *state, on bool) { s.copyAnyType = on }},
		{"characters are not made by one copy only", real1, real1.WithChar(true), func(s *state, on bool) { s.noChar = on }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := fresh()
			put(s, "/s", c.a)
			put(s, "/s", c.b)
			many(s, "/s")
			c.set(s, true)
			s.copyLoc(Loc{src, "/s"}, Loc{dst, "/one"}, hop)
			c.set(s, false)
			s.copyLoc(Loc{src, "/s"}, Loc{dst, "/two"}, hop)
			if !at(s, "/two", c.a) || !at(s, "/two", c.b) {
				t.Errorf("a %v b %v, want both", at(s, "/two", c.a), at(s, "/two", c.b))
			}
		})
	}

	// a Dart function records the name that the cut of each write dropped, and a write under a condition is recorded
	// though the element is there
	t.Run("two names cut off in Dart", func(t *testing.T) {
		s := fresh()
		s.fn = &sg.Func{ID: "package:p/g.dart#g"}
		s.guarded = true
		put(s, "/a", real1)
		put(s, "/b", real1)
		many(s, "/f")
		deep := strings.Repeat("/u", s.eng.opts.K+4)
		s.copyLoc(Loc{src, ""}, Loc{dst, deep}, func(f found) *why {
			w := hop(f)
			w.mk().guards = guard
			return w
		})
		var names []string
		for k, m := range s.cutNames {
			if k.e == real1 {
				for n := range m {
					names = append(names, n)
				}
			}
		}
		slices.Sort(names)
		if len(names) != 2 {
			t.Errorf("cut names %v, want the two of /a and /b", names)
		}
	})
}

// A value that a later element may write over, and an order of reads and writes, need every element.
func TestCopyNumbersNothingForSeedsAndOrder(t *testing.T) {
	answer := &collected{found: make([]found, copyMin)}
	for name, s := range map[string]*state{"seed": {spec: &specCtx{}}, "order": {order: &cellOrder{}}} {
		if s.classesOf(answer) != nil {
			t.Errorf("%s: the elements are numbered", name)
		}
	}
	if (&state{}).classesOf(answer) == nil {
		t.Error("without them the elements are numbered")
	}
}
