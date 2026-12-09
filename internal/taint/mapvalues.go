package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// symDartMapValues is the getter whose result is the values of a map.
const symDartMapValues = "dart:core#Map.values"

// mapValuesOwner is the map that `m.values` is read from when the value is that call (the map is the argument 0 of the getter),
// and nil otherwise.
//
// A for-in over `m.values` gives the objects that the map holds, not copies of them: a write through the variable of the loop is a
// write to the object that `m[k]` gives. The element cells of the loop are the cells of the map's values, so the iterator takes the
// map's locations for them (computeLocs). The model of Map.values cannot say it with an alias flow: that makes the whole result
// the same storage as the map, and a read of the result (`m.values.first`) then reads the cells of the keys as well (`keyToValuesC`
// of testdata/dart/cases/litcells has a key that must not reach a value).
func mapValuesOwner(v *sg.Value) *sg.Value {
	in := v.Instr
	if in == nil || in.Op != ir.OpCall || in.Callee == nil || in.Callee.Symbol != symDartMapValues || len(in.Args) < 1 {
		return nil
	}
	return in.Args[0]
}

// symDartMapEntries is the getter whose result is the entries of a map.
const symDartMapEntries = "dart:core#Map.entries"

// mapEntryOwner is the map that v is an entry of when v is the variable of a for-in over `m.entries` (through the copies of the
// variable), and nil otherwise. `e.value` of such an entry is the object that `m[k]` gives, as an element of `m.values` is
// (fieldLoadLocs).
func mapEntryOwner(v *sg.Value) *sg.Value {
	for i := 0; i < 8 && v != nil && v.Instr != nil; i++ {
		in := v.Instr
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && len(in.Dsts) == 3 && in.Dsts[2] == v && len(in.Args) == 1 &&
			(in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS):
			start := in.Args[0].Instr
			if start == nil || start.Op != ir.OpCall || start.Callee == nil || start.Callee.Symbol != symRangeStart || len(start.Args) != 1 {
				return nil
			}
			e := start.Args[0].Instr
			if e == nil || e.Op != ir.OpCall || e.Callee == nil || e.Callee.Symbol != symDartMapEntries || len(e.Args) < 1 {
				return nil
			}
			return e.Args[0]
		default:
			return nil
		}
	}
	return nil
}

// mapEntryValueLocs are the locations of `e.value` for an entry of a map: the cells of the values of the map and the objects that were
// put into them.
func (s *state) mapEntryValueLocs(base *sg.Value) []Loc {
	m := mapEntryOwner(base)
	if m == nil || !isDartFunc(s.fn.ID) {
		return nil
	}
	slots := suffix(s.locs(m), "[]")
	return append(suffix(slots, "*"), s.elemPointees(slots)...)
}
