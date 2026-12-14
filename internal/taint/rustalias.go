package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Pointers held in the cells of other values (Rust).
//
// `make(&log, v)` puts the `&log` it was given into the field of the `Guard` it returns, and a method of the guard writes through
// `self.log`. In `make` ptrAlias says that the cell `log` of the result holds a pointer to the parameter; the summary says it
// (AliasOut, the same as Dart's), and the caller adds it to its own ptrAlias (callAliases), so that a write through the field of the
// result is a write to the variable that the caller gave. Without it the write lands in the copy that the field holds.

// slotAliasOuts calls add for each cell of a parameter, or of a result (rets, idx: the places that each result is made of), that holds
// a pointer to (a part of) a parameter.
func (s *state) slotAliasOuts(rets []Loc, idx []int, add func(AliasOut)) {
	for slot, targets := range s.ptrAlias {
		var from []AliasOut
		if p, ok := s.paramRoot[slot.Root]; ok {
			from = append(from, AliasOut{Kind: OutParam, Index: p, Path: slot.Path})
		}
		for i, l := range rets {
			if l.Root == slot.Root && pathHasPrefix(slot.Path, l.Path) {
				from = append(from, AliasOut{Kind: OutResult, Index: idx[i], Path: slot.Path[len(l.Path):]})
			}
		}
		if len(from) == 0 {
			continue
		}
		for t := range targets {
			p, ok := s.paramRoot[t.Root]
			if !ok {
				continue
			}
			for _, f := range from {
				if f.Kind == OutParam && f.Index == p && f.Path == t.Path {
					continue
				}
				f.Param, f.TPath = p, t.Path
				add(f)
			}
		}
	}
}

// rustSlotAliases are the OutResult and OutParam entries of a Rust function (the aliasRet entries are retSummaryAliases').
func (s *state) rustSlotAliases() []AliasOut {
	var rets []Loc
	var idx []int
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				for _, l := range s.locs(r) {
					rets = append(rets, l)
					idx = append(idx, i)
				}
			}
		}
	}
	seen := map[AliasOut]bool{}
	var out []AliasOut
	s.slotAliasOuts(rets, idx, func(a AliasOut) {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	})
	return out
}

// collectRustAliasCalls lists the calls of one function, whose summary may say an alias (callAliases).
func (s *state) collectRustAliasCalls() {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpCall && in.Callee != nil && (in.StaticID != "" || len(in.Candidates) == 1) {
				s.aliasCalls = append(s.aliasCalls, in)
			}
		}
	}
}
