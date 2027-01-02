package taint

import (
	"fmt"
	"runtime"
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
	src := Root{str, -1}
	dst := Root{str, 0}
	// deep is a destination below the depth limit: what lands there is cut to the one cell cut. Only there, and in a cell
	// that widens, are elements compared
	const cut, deep = "/u/v/w", "/u/v/w/z"
	x, y := ParamElem(1, "/p"), ParamElem(1, "/q")
	real1 := RealElem("user_input", "site-1")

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
		put(s, "/a/z", x)
		put(s, "/b/z", x)
		many(s, "/f")
		s.copyLoc(Loc{src, ""}, Loc{dst, "/u/v"}, hop)
		if !at(s, "/u/v/a", x) || !at(s, "/u/v/b", x) {
			t.Errorf("a %v b %v, want both", at(s, "/u/v/a", x), at(s, "/u/v/b", x))
		}
	})

	t.Run("two elements", func(t *testing.T) {
		s := fresh()
		put(s, "/a", x)
		put(s, "/b", y)
		many(s, "/f")
		s.copyLoc(Loc{src, ""}, Loc{dst, deep}, hop)
		if !at(s, cut, x) || !at(s, cut, y) {
			t.Errorf("x %v y %v, want both", at(s, cut, x), at(s, cut, y))
		}
	})

	// more elements than a cell keeps the bits of one by one
	t.Run("very many elements in one cell", func(t *testing.T) {
		s := fresh()
		const n = 2000
		for i := range n {
			put(s, fmt.Sprintf("/a%d", i), RealElem("user_input", fmt.Sprintf("s%d", i)))
		}
		s.copyLoc(Loc{src, ""}, Loc{dst, deep}, hop)
		if got := len(s.cells[dst][cut]); got != n {
			t.Errorf("%d elements, want %d", got, n)
		}
	})

	t.Run("two marks", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		s.marks.set(ref{Loc{src, "/s"}, real1}, markWidened)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, deep}, func(f found) *why {
			w := hop(f)
			w.mark = s.markOf(f)
			return w
		})
		if m := s.marks.get(ref{Loc{dst, cut}, real1}); m != 0 {
			t.Errorf("mark %v, want none: the element also came without one", m)
		}
	})

	t.Run("two chains of guards", func(t *testing.T) {
		s := fresh()
		put(s, "/s", real1)
		put(s, "/s/t", real1)
		many(s, "/s/t")
		guarded(s, "/s", real1)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, deep}, hop)
		if gs := chain(t, s, cut, real1); len(gs) != 0 {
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
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, deep}, func(f found) *why {
			if !changed && f.E == real1 {
				changed = true
				s.cells[src]["/s/t"][real1].mk().guards = nil
				s.guardEpoch++
			}
			return hop(f)
		})
		if gs := chain(t, s, cut, real1); len(gs) != 0 {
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
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, deep}, func(f found) *why {
			if !lowered && f.E == real1 {
				lowered = true
				s.lowerMark(ref{Loc{src, "/s/t"}, real1}, 0)
			}
			w := hop(f)
			w.mark = s.markOf(f)
			return w
		})
		if m := s.marks.get(ref{Loc{dst, cut}, real1}); m != 0 {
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
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, "/u/v/one/z"}, hop)
		s.lowerMark(ref{Loc{src, "/s/t"}, real1}, 0)
		s.copyLoc(Loc{src, "/s/t"}, Loc{dst, "/u/v/two/z"}, hop)
		if m := s.marks.get(ref{Loc{dst, "/u/v/two"}, real1}); m != 0 {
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
		s.copyLoc(Loc{src, ""}, Loc{dst, deep}, hop)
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
		s.copyLoc(Loc{src, ""}, Loc{dst, deep}, func(f found) *why {
			w := hop(f)
			w.mk().guards = guard
			return w
		})
		if !s.capMerged {
			t.Error("the copy did not say that a captured part was dropped")
		}
	})

	t.Run("each try of a number", func(t *testing.T) {
		// a cell of a number that is full, and a byte read out of a text: both tries are counted
		s := fresh()
		number := Root{&sg.Value{Class: ir.ClassNumber, Type: "byte"}, -1}
		held := int32(maxCellElems + 1)
		s.paramElems = map[Loc]*int32{{number, ""}: &held}
		put(s, "/s", ParamElem(1, "/p"))
		put(s, "/s/t", ParamElem(1, "/p/t"))
		many(s, "/s/t")
		s.copyLoc(Loc{src, "/s/t"}, Loc{number, ""}, hop)
		if s.charCount != 2 {
			t.Errorf("char_reads %d, want 2", s.charCount)
		}
	})

	// one answer of collect, copied in two ways
	t.Run("characters are not made by one copy only", func(t *testing.T) {
		s := fresh()
		charA := real1.WithChar(true)
		put(s, "/s", real1)
		put(s, "/s", charA)
		many(s, "/s")
		s.noChar = true
		s.copyLoc(Loc{src, "/s"}, Loc{dst, deep}, hop)
		s.noChar = false
		s.copyLoc(Loc{src, "/s"}, Loc{dst, "/x/y/z/w"}, hop)
		if !at(s, "/x/y/z", real1) || !at(s, "/x/y/z", charA) {
			t.Errorf("without %v with %v, want both", at(s, "/x/y/z", real1), at(s, "/x/y/z", charA))
		}
	})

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

// What a copy remembers grows with what it looked at, not with the cells of the destination times the elements of the
// source.
func TestCopyOnceAllocation(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	src, dst := Root{str, -1}, Root{str, 0}
	for name, path := range map[string]string{"not cut": "", "cut, many cells": "/u/v"} {
		t.Run(name, func(t *testing.T) {
			allocated := func(n int) uint64 {
				s := &state{eng: &Engine{opts: DefaultOptions()}, fn: &sg.Func{ID: "p.f"}, cells: map[Root]map[string]Set{}}
				for i := range n {
					s.add(Loc{src, fmt.Sprintf("/a%d/b", i)}, RealElem("user_input", fmt.Sprintf("site-%d", i)), &why{})
				}
				// the answer and the cells of the destination are made by the first copy: the second is what is measured
				hop := func(f found) *why { return &why{from: &ref{f.Cell, f.Orig}} }
				s.copyLoc(Loc{src, ""}, Loc{dst, path}, hop)
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				s.copyLoc(Loc{src, ""}, Loc{dst, path}, hop)
				runtime.ReadMemStats(&after)
				return after.TotalAlloc - before.TotalAlloc
			}
			small, large := allocated(8000), allocated(32000)
			// four times the cells: about 4 times the bytes when linear, about 16 times when quadratic
			if large > 7*small+64<<10 {
				t.Errorf("8000 cells allocate %d bytes, 32000 allocate %d bytes", small, large)
			}
			// where no path is cut, nothing is compared and so nothing is remembered
			if path == "" && large > 1<<20 {
				t.Errorf("32000 cells that are not compared allocate %d bytes", large)
			}
		})
	}
}
