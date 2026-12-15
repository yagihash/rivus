package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What get_mut, values, values_mut and iter_mut of a map hand out is an alias of the map's storage (a model flow with alias), and a write
// through it lands in the cells of the call's result and of the map. Where the call says which key it hands out, the write lands in
// the cell of that key, so a read of the same constant key meets it as it meets any write to that cell, and a read of another
// constant key does not (mapkeycells.go). get_mut("k") hands out the value of the key "k": the cell of "k". A key that is not a
// constant stays the whole map, and a read of a constant key then carries the note of mapkeyalias.go.
// BTreeMap's three are modelled the same way and go through the same branches below (mapAliasCell, aliasedMapCells).
func isMapGetMut(sym string) bool {
	return sym == "std::collections::HashMap::get_mut" || sym == "std::collections::BTreeMap::get_mut"
}

func isMapValuesMut(sym string) bool {
	return sym == "std::collections::HashMap::values_mut" || sym == "std::collections::BTreeMap::values_mut"
}

func isMapIterMut(sym string) bool {
	return sym == "std::collections::HashMap::iter_mut" || sym == "std::collections::BTreeMap::iter_mut"
}

// mapAliasCell is the cell of the map that the alias result of the call hands out, and "" when the call hands out the whole map.
// a model whose alias flow is from `arg0[]` (`values`) hands out the cell of the values ("[]"), not the keys: the objects in it are shared with the map (a `RefCell` among them is
// written through the shared view), and the keys must stay out of what a read of the result finds.
func (s *state) mapAliasCell(in *sg.Instr) string {
	if in.Callee != nil && s.eng.aliasValueCells[in.Callee.Symbol] && len(in.Args) >= 1 {
		return "[]"
	}
	if in.Callee == nil || !isMapGetMut(in.Callee.Symbol) || len(in.Args) < 2 || !isMapType(in.Args[0].Type) {
		return ""
	}
	return constKeySeg(throughCopies(in.Args[1]))
}

// aliasCellLocs are the locations of an alias result that hands out one cell of its argument (mapAliasCell): the result's own, and
// that cell of the argument's. An argument that is the address of a local cell (`&mut m`) stands for what was stored in the cell, as in
// aliasLocs: the map that was moved there is the one whose cell is written.
func (s *state) aliasCellLocs(arg *sg.Value, own []Loc, cell string) []Loc {
	base := s.locs(arg)
	return append(append([]Loc(nil), own...), suffix(append(append([]Loc(nil), base...), s.storedInAllocs(base)...), cell)...)
}

// wholeCellAliases tells where the whole cell of a map may hold a write through an alias, in this function: the maps whose
// values_mut or iter_mut were taken (allKeys: a write through them is a write to every value, so it reaches a read of any
// key as it is, and it is no over-approximation), and the maps that another alias of the whole map was taken of (get_mut by a key
// that is not a constant, and so on: the key written is not known).
type wholeCellAliases struct {
	allKeys, unknownKey []Loc
}

// aliasedMapCells lists them once for the function.
func (s *state) aliasedMapCells() *wholeCellAliases {
	if s.wholeAliases != nil {
		return s.wholeAliases
	}
	w := &wholeCellAliases{}
	s.wholeAliases = w
	if len(s.eng.aliasArgs) == 0 {
		return w
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpCall || in.Callee == nil || len(in.Args) == 0 {
				continue
			}
			i, ok := s.eng.aliasArgs[in.Callee.Symbol]
			if !ok || i >= len(in.Args) || indexOfMapByConst(in) || !isMapType(in.Args[i].Type) {
				continue
			}
			base := s.locs(in.Args[i])
			switch {
			case (s.eng.aliasValueCells[in.Callee.Symbol] || isMapValuesMut(in.Callee.Symbol) || isMapIterMut(in.Callee.Symbol)) && i == 0 && isMapType(in.Args[0].Type):
				w.allKeys = append(w.allKeys, base...)
			case s.mapAliasCell(in) == "":
				w.unknownKey = append(w.unknownKey, base...)
			}
		}
	}
	return w
}

// writtenToEveryKey reports whether what the cell of the whole map holds can only be a write through values_mut or iter_mut of the
// map: the whole cell is no key's, but it is the write to all of them.
func (s *state) writtenToEveryKey(cell Loc) bool {
	w := s.aliasedMapCells()
	in := func(ls []Loc) bool {
		for _, l := range ls {
			if l.Root == cell.Root && pathHasPrefix(cell.Path, l.Path) {
				return true
			}
		}
		return false
	}
	return in(w.allKeys) && !in(w.unknownKey)
}
