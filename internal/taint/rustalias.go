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
		rustHeld := s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart && holdsAliasCall(s, targets)
		from := s.slotOwners(slot, rets, idx)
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
				f.Param, f.TPath, f.Spare = p, t.Path, s.spareAlias[[2]Loc{slot, t}]
				add(f)
				if rustHeld {
					f.Held = true
					add(f) // the cell holds the clone itself, not a pointer that may be replaced: a caller takes the two as the same storage
				}
			}
		}
	}
}

// slotOwners are the parameters and the results (rets, idx) that the cell slot is a cell of, as entries with Kind, Index and Path set.
func (s *state) slotOwners(slot Loc, rets []Loc, idx []int) []AliasOut {
	var out []AliasOut
	if p, ok := s.paramRoot[slot.Root]; ok {
		out = append(out, AliasOut{Kind: OutParam, Index: p, Path: slot.Path})
	}
	for i, l := range rets {
		if l.Root == slot.Root && pathHasPrefix(slot.Path, l.Path) {
			out = append(out, AliasOut{Kind: OutResult, Index: idx[i], Path: slot.Path[len(l.Path):]})
		}
	}
	return out
}

// rustSlotAliases are the OutResult and OutParam entries of a Rust function (the aliasRet entries are retSummaryAliases').
func (s *state) rustSlotAliases() []AliasOut {
	rets, idx := s.resultLocsWithOrigins()
	var out []AliasOut
	s.slotAliasOuts(rets, idx, func(a AliasOut) { out = append(out, a) })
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

// aliasSibling is the Kind of an AliasOut that says that the cells Path and TPath of the result Index hold clones of one `Rc`
// (`World { tx, repo }` where `repo` holds `tx.clone()`: `w.repo.tx` and `w.tx`): a write through one is a write through the other. The
// pointee is made inside the function, so no parameter says it (Param is not used), and the caller of a function that hands back the
// struct has no clone of its own to tell the two cells apart.
const aliasSibling = "sibling"

// rustSiblingAliases are the aliasSibling entries of this function: two cells of a result that hold pointers to the same storage that is
// not a parameter's (the ones of a parameter are slotAliasOuts'). Only when a loaded model hands back the storage of an argument
// (`Rc::clone`): without one a pointer is not shared by a clone, and no write through a cell is a write through another.
func (s *state) rustSiblingAliases() []AliasOut {
	if len(s.eng.aliasArgs) == 0 || len(s.ptrAlias) == 0 {
		return nil
	}
	rets, idx := s.resultLocsWithOrigins()
	type slotAt struct {
		idx  int
		path string
	}
	held := map[slotAt]map[Loc]struct{}{}
	for slot, targets := range s.ptrAlias {
		for i, l := range rets {
			if l.Root != slot.Root || !pathHasPrefix(slot.Path, l.Path) {
				continue
			}
			k := slotAt{idx[i], slot.Path[len(l.Path):]}
			if held[k] == nil {
				held[k] = map[Loc]struct{}{}
			}
			// the storage the cell holds, and what that cell holds in turn (the clone of `&tx` points at the cell of `tx`, which holds the Rc)
			for t := range targets {
				held[k][t] = struct{}{}
				for u := range s.ptrAlias[t] {
					held[k][u] = struct{}{}
				}
			}
		}
	}
	var out []AliasOut
	for a, as := range held {
		for b, bs := range held {
			if a.idx != b.idx || a.path >= b.path || pathHasPrefix(a.path, b.path) || pathHasPrefix(b.path, a.path) {
				continue
			}
			for t := range as {
				if _, ok := bs[t]; !ok || t.Root.V == nil {
					continue
				}
				if _, isParam := s.paramRoot[t.Root]; isParam {
					continue
				}
				out = append(out, AliasOut{Kind: aliasSibling, Index: a.idx, Path: a.path, TPath: b.path})
				break
			}
		}
	}
	return out
}

// addSiblings records that the two cells hold the same storage, and reports whether it is new.
func (s *state) addSiblings(a, b Loc) bool {
	if a == b {
		return false
	}
	changed := false
	for _, p := range [2][2]Loc{{a, b}, {b, a}} {
		m := s.sibCells[p[0]]
		if m == nil {
			if s.sibCells == nil {
				s.sibCells = map[Loc]map[Loc]struct{}{}
			}
			m = map[Loc]struct{}{}
			s.sibCells[p[0]] = m
		}
		if _, ok := m[p[1]]; !ok {
			m[p[1]] = struct{}{}
			changed = true
		}
	}
	return changed
}

// copySiblings gives the cells of the copy that a store of a whole struct makes (dsts, found from the store in when nil) the siblings
// that the cells of the original (below src) have, as buildPtrAlias does for ptrAlias.
func (s *state) copySiblings(src Loc, dsts *[]Loc, in *sg.Instr) bool {
	type pair struct{ a, b Loc }
	var add []pair
	for slot, ts := range s.sibCells {
		if slot.Root != src.Root || !pathHasPrefix(slot.Path, src.Path) {
			continue
		}
		if *dsts == nil {
			*dsts = s.slotsOf(in)
		}
		for _, d := range *dsts {
			for t := range ts {
				if t.Root != src.Root || !pathHasPrefix(t.Path, src.Path) {
					continue
				}
				add = append(add, pair{Loc{d.Root, d.Path + slot.Path[len(src.Path):]}, Loc{d.Root, d.Path + t.Path[len(src.Path):]}})
			}
		}
	}
	grew := false
	for _, p := range add {
		if s.addSiblings(p.a, p.b) {
			grew = true
		}
	}
	return grew
}

// copySources are the cells whose pointers a store of a whole struct copies into its cell: the places of the stored value and, for Rust,
// those of the value it is a copy or a load of (`Shop { tx, users }` stores a copy of `users`, and the pointers are held in the cell of
// the variable).
func (s *state) copySources(in *sg.Instr) []Loc {
	v := storedValue(in)
	return append(s.locs(v)[:len(s.locs(v)):len(s.locs(v))], s.copyOrigins(v)...)
}

// copyOrigins are the cells of the variable that the value v is a copy or a load of (Rust: a struct that is moved out of a variable is a
// copy of it, and the pointers it holds are recorded at the variable's cell, not at the temporary). Nothing for another language.
func (s *state) copyOrigins(v *sg.Value) []Loc {
	if v == nil || v.Kind != sg.KResult || v.Instr == nil || !s.eng.prog.HasEnv || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		return nil
	}
	var out []Loc
	for depth := 0; depth < 8 && v.Kind == sg.KResult && v.Instr != nil; depth++ {
		if v.Instr.Op == ir.OpLoad {
			return append(out, s.loadAddr(v.Instr)...)
		}
		if v.Instr.Op != ir.OpCopy || len(v.Instr.Args) != 1 {
			break
		}
		v = v.Instr.Args[0]
		out = append(out, s.locs(v)...)
	}
	return out
}

// resultLocsWithOrigins are resultLocs with, for each returned struct that is a copy or a load of a variable, the cells of the variable
// (`let mut r = Repo { .. }; r.tenant = ..; r`: the aliases are recorded at `r`).
func (s *state) resultLocsWithOrigins() (rets []Loc, idx []int) {
	rets, idx = s.resultLocs(nil)
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				for _, l := range s.copyOrigins(r) {
					rets = append(rets, l)
					idx = append(idx, i)
				}
			}
		}
	}
	return rets, idx
}
