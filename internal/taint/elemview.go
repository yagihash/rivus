package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// elemViewOwner is the collection whose elements (the objects it holds) v holds too, when v is that collection itself, a copy of it,
// or a copy made by a method of elemKeepers (`l.toList()`, `l.where(f)`). ok is false when there is no such collection: the view is
// one of a map, or the copies go round. A v that is no view gives (v, true): it is its own owner. It is mapViewOwner for a List (or any
// Iterable that keeps its elements in the cell `[]`): the elements are references, so a write through an element of the copy, or
// of the receiver of `l.forEach(f)`, is a write to the object that `l[i]` gives. A view of a map (`m.values`, `m.entries`) is the
// business of mapViewOwner, and is left to it.
func elemViewOwner(v *sg.Value) (owner *sg.Value, ok bool) {
	var mark chainMark
	for v != nil && !mark.seen(v) {
		in := v.Instr
		if in == nil {
			return v, true
		}
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && in.Callee != nil && len(in.Dsts) >= 1 && in.Dsts[0] == v && len(in.Args) >= 1 && elemKeepers[in.Callee.Symbol]:
			v = in.Args[0]
		default:
			if in.Op == ir.OpCall && in.Callee != nil && (in.Callee.Symbol == symDartMapValues || in.Callee.Symbol == symDartMapEntries) {
				return nil, false
			}
			return v, true
		}
	}
	return nil, false
}

// elemViewOf is the owner of v when v is a view of another collection (a copy, `l.toList()`), and not v itself.
// When ok is false, v is not such a view and the returned value is not meant to be used (it may be v itself or nil).
func elemViewOf(v *sg.Value) (*sg.Value, bool) {
	o, ok := elemViewOwner(v)
	return o, ok && o != v
}

func isElemView(v *sg.Value) bool {
	_, ok := elemViewOf(v)
	return ok
}
