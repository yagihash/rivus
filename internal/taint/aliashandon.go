package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/sg"
)

// What a constructor handed back and is handed on (Go).
//
// A function, or a method, that calls a constructor may return what it got, put it or one of its fields into another object,
// or copy it. ptrAlias already knows what the result then holds, so this emitter reads ptrAlias by the root of each result
// (heldParams) rather than adding a rule over the store instructions. What of that is said is decided by handsOn alone: only
// the parameters that the summary of a callee says its result holds.

// handedOn is a parameter, or a part of one, that the result of a call of this function holds.
type handedOn struct {
	param int
	tpath string
}

// handedOnTargets are what the summaries of the functions called here say their results hold, of this function's parameters.
func (s *state) handedOnTargets() map[handedOn]bool {
	held := map[handedOn]bool{}
	for _, in := range s.aliasCalls {
		fns, bindings := s.callees(in)
		if len(fns) != 1 || fns[0].fn == nil {
			continue
		}
		sum := s.sumOf(fns[0].fn)
		if sum == nil {
			continue
		}
		argv := append(append([]*sg.Value(nil), in.Args...), bindings...)
		for _, a := range sum.Aliases {
			if a.Kind != OutResult || a.Param >= len(argv) || argv[a.Param] == nil {
				continue
			}
			for _, t := range s.argReferents(argv[a.Param], a.TPath) {
				if p, ok := s.paramRoot[t.Root]; ok {
					held[handedOn{p, t.Path}] = true
				}
			}
		}
	}
	return held
}

// handsOn is the one condition of what the emitter says: the cell of a result holds what a callee's result held.
func handsOn(a AliasOut, held map[handedOn]bool) bool { return held[handedOn{a.Param, a.TPath}] }

// handedOnAliases are the OutResult entries, of a function or a method, that handsOn lets through.
func (s *state) handedOnAliases(g *heldGraph) []AliasOut {
	held := s.handedOnTargets()
	if len(held) == 0 {
		return nil
	}
	var out []AliasOut
	for _, r := range s.resultRoots() {
		for _, a := range s.heldParams(g, Loc{r.root, ""}, "", r.root) {
			if handsOn(a, held) {
				a.Kind, a.Index = OutResult, r.index
				out = append(out, a)
			}
		}
	}
	return out
}

// resultRoot is an object that the result of this index is, or is a copy of.
type resultRoot struct {
	root  Root
	index int
}

// resultRoots are the objects handed back by pointer or in an interface (madeResults), and the values handed back with the
// variables that they are copies of (copyOf), in an order that does not depend on a map.
func (s *state) resultRoots() []resultRoot {
	var out []resultRoot
	add := func(r Root, i int) {
		if _, given := s.paramRoot[r]; given || r.V == nil || r.V.Kind == sg.KGlobal {
			return
		}
		if x := (resultRoot{r, i}); !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	for r, indexes := range s.madeResults() {
		for _, i := range indexes {
			add(r, i)
		}
	}
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		if pointerLike(r) || l.Path != "" {
			return
		}
		seen := map[Loc]bool{l: true}
		work := []Loc{l}
		for len(work) > 0 {
			c := work[len(work)-1]
			work = work[:len(work)-1]
			add(c.Root, i)
			for _, src := range s.copyOf[c] {
				if !seen[src] && src.Path == "" {
					seen[src] = true
					work = append(work, src)
				}
			}
		}
	})
	slices.SortFunc(out, func(a, b resultRoot) int {
		if c := cmpLoc(Loc{a.root, ""}, Loc{b.root, ""}); c != 0 {
			return c
		}
		return a.index - b.index
	})
	return out
}
