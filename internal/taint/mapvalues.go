package taint

import (
	"strings"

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
//
// The result may have been kept in a variable (a copy) or passed through a method that hands back the same objects in a list, a set
// or a lazy view (`m.values.toList()`): these are the same objects too (mapViewOwner).
func mapValuesOwner(v *sg.Value) *sg.Value {
	return mapViewOwner(v, symDartMapValues)
}

// elemKeepers are the methods of an Iterable whose result holds the very objects of the receiver (a copy of the list, not of the
// objects), so that a write through an element of the result is a write to the object of the receiver.
var elemKeepers = map[string]bool{
	"dart:core#Iterable.toList":    true,
	"dart:core#Iterable.toSet":     true,
	"dart:core#Iterable.where":     true,
	"dart:core#Iterable.take":      true,
	"dart:core#Iterable.skip":      true,
	"dart:core#Iterable.takeWhile": true,
	"dart:core#Iterable.skipWhile": true,
	"dart:core#Iterable.whereType": true,
	"dart:core#Iterable.cast":      true,
}

// keepsElems says whether the result of the call holds the very objects of the elements of its first operand: a method of
// elemKeepers, or a call that says that its result is a new collection of them (ir.ElemsCopy: `List.of(l)`, `l.reversed`; ir.ElemsEntries: `Map.of(m)`).
func keepsElems(in *sg.Instr) bool {
	return in.Callee != nil && (elemKeepers[in.Callee.Symbol] || in.Elems == ir.ElemsCopy || in.Elems == ir.ElemsEntries)
}

// mapViewOwner is the map that v is the getter sym (Map.values or Map.entries) of, through copies of it and the methods of elemKeepers,
// and nil otherwise.
func mapViewOwner(v *sg.Value, sym string) *sg.Value {
	var mark chainMark
	for v != nil && v.Instr != nil && !mark.seen(v) {
		in := v.Instr
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && in.Callee != nil && len(in.Dsts) >= 1 && in.Dsts[0] == v && len(in.Args) >= 1:
			if in.Callee.Symbol == sym {
				return in.Args[0]
			}
			if !keepsElems(in) {
				return nil
			}
			v = in.Args[0]
		default:
			return nil
		}
	}
	return nil
}

const (
	symIterableForEach = "dart:core#Iterable.forEach"
	symIterableMap     = "dart:core#Iterable.map"
)

// symDartMapEntries is the getter whose result is the entries of a map.
const symDartMapEntries = "dart:core#Map.entries"

// mapEntryOwner is the map that v is an entry of when v is the variable of a for-in over `m.entries`, or an element that a member
// hands out of it (`m.entries.first`), through the copies of the variable, and nil otherwise. `e.value` of such an entry is the object that `m[k]` gives, as an element of `m.values` is
// (the `OpFieldLoad` of computeLocs).
func (s *state) mapEntryOwner(v *sg.Value) *sg.Value {
	var mark chainMark
	for v != nil && v.Instr != nil && !mark.seen(v) {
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
			return mapViewOwner(start.Args[0], symDartMapEntries)
		case in.Op == ir.OpCall && len(in.Dsts) >= 1 && in.Dsts[0] == v:
			for _, owner := range s.elementOwners(in) {
				if m := mapViewOwner(owner, symDartMapEntries); m != nil {
					return m
				}
			}
			return nil
		default:
			return nil
		}
	}
	return nil
}

// mapEntryValueLocs are the locations of `e.value` for an entry of a map: the cells of the values of the map and the objects that were
// put into them.
func (s *state) mapEntryValueLocs(base *sg.Value) []Loc {
	m := s.mapEntryOwner(base)
	if m == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return nil
	}
	return s.mapValueCells(m)
}

// mapValueCells are the cells of the values of the map m and the objects that were put into them.
func (s *state) mapValueCells(m *sg.Value) []Loc {
	slots := suffix(s.locs(m), "[]")
	return append(suffix(slots, "*"), s.elemPointees(slots)...)
}

// mapCallbackDsts are the places that a write of the callback of `m.values.forEach(f)` (or of `.map`, and of `m.entries`) lands in
// besides the receiver: the callback gets the values (or the entries) of the map one at a time, and writes through its parameter
// (the output o) to the objects that the map holds. Where the call does not tell which map the receiver is a view of, there are
// none.
func (s *state) mapCallbackDsts(cc *callCtx, o Output) []Loc {
	if cc.rd == nil || o.Index != 0 || (cc.sym != symIterableForEach && cc.sym != symIterableMap) || cc.in == nil ||
		len(cc.in.Args) < 1 || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return nil
	}
	recv := cc.in.Args[0]
	var cells []Loc
	path := o.Path
	if m := mapValuesOwner(recv); m != nil {
		cells = s.mapValueCells(m)
	} else if l, ok := elemViewOwner(recv); ok && pointerLike(l) {
		cells = s.mapValueCells(l)
	} else if m := mapViewOwner(recv, symDartMapEntries); m != nil && strings.HasPrefix(o.Path, "/value/*") {
		// the parameter is an entry: its `value` is the object of the map
		cells, path = s.mapValueCells(m), strings.TrimPrefix(o.Path, "/value/*")
	}
	out := make([]Loc, 0, len(cells))
	for _, l := range cells {
		out = append(out, Loc{l.Root, l.Path + path})
	}
	return out
}

// mapValuesArgDsts are the places that a write of a callee to the elements of a parameter lands in when the argument is `m.values`
// (or a list made of it): the elements are the objects that the map holds, and the map keeps its values in the cell `[]`, as a list
// does its elements, so the path of the write is the same below the map.
func (s *state) mapValuesArgDsts(arg *sg.Value, o Output) []Loc {
	if arg == nil || !strings.HasPrefix(o.Path, "/[]") || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return nil
	}
	m := mapValuesOwner(arg)
	if m == nil {
		var ok bool
		if m, ok = elemViewOf(arg); !ok {
			return nil
		}
	}
	var out []Loc
	for _, l := range s.locs(m) {
		out = append(out, Loc{l.Root, l.Path + o.Path})
	}
	return out
}

// mapListAliases make the cell of the elements of a list made of `m.values` (`m.values.toList()`) hold pointers to the objects of the
// map: a write through an element reaches the object, while the list stays storage of its own (a write to the list, `l.add(x)`, does
// not reach the map, and a read of the list does not read the keys of the map). It reports whether something was added.
func (s *state) mapListAliases() bool {
	changed := false
	for _, in := range s.mapLists {
		m := mapValuesOwner(in.Dsts[0])
		if m == nil {
			var ok bool
			if m, ok = elemViewOf(in.Dsts[0]); !ok {
				continue
			}
		}
		targets := s.mapValueCells(m)
		for _, slot := range suffix(s.locs(in.Dsts[0]), "[]") {
			for _, t := range targets {
				if s.addAlias(slot, t) {
					changed = true
				}
			}
		}
	}
	return changed
}
