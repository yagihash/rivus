package taint

import (
	"github.com/yagihash/rivus/internal/sg"
)

// What a constructor handed back and is handed on (Go).
//
// A function, or a method, that calls a constructor may return what it got, put it or one of its fields into another object,
// or copy it. ptrAlias already knows what the result then holds, so this emitter reads ptrAlias at each result (heldParams)
// rather than adding a rule over the store instructions. What of that is said is decided by handsOn alone: only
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

// handedOnAliases are the OutResult entries, of a function or a method, that handsOn lets through: of the objects handed back
// by pointer or in an interface (madeResults), and of the cells that a value handed back is a copy of (resultParts).
func (s *state) handedOnAliases(g *heldGraph) []AliasOut {
	held := s.handedOnTargets()
	if len(held) == 0 {
		return nil
	}
	var out []AliasOut
	add := func(i int, cell Loc, path string) {
		// (a cell of a parameter or of a package variable is not one that the function made)
		if _, given := s.paramRoot[cell.Root]; given || cell.Root.V == nil || cell.Root.V.Kind == sg.KGlobal {
			return
		}
		for _, a := range s.heldParams(g, cell, path, cell.Root) {
			if handsOn(a, held) {
				a.Kind, a.Index = OutResult, i
				out = append(out, a)
			}
		}
	}
	for r, indexes := range s.madeResults() {
		for _, i := range indexes {
			add(i, Loc{r, ""}, "")
		}
	}
	s.resultParts(add)
	return out // (boundAliases sorts them: the order of the map does not show)
}
