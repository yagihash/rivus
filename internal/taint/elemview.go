package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// elemViewOwner is the collection whose elements (the objects it holds) v holds too, when v is that collection itself, a copy of it,
// or a copy made by a method of elemKeepers (`l.toList()`, `l.where(f)`), and nil otherwise. It is mapViewOwner for a List (or any
// Iterable that keeps its elements in the cell `[]`): the elements are references, so a write through an element of the copy, or
// of the receiver of `l.forEach(f)`, is a write to the object that `l[i]` gives. A view of a map (`m.values`, `m.entries`) is the
// business of mapViewOwner, and is left to it.
func elemViewOwner(v *sg.Value) *sg.Value {
	for i := 0; i < 8 && v != nil; i++ {
		in := v.Instr
		if in == nil {
			return v
		}
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && in.Callee != nil && len(in.Dsts) >= 1 && in.Dsts[0] == v && len(in.Args) >= 1 && elemKeepers[in.Callee.Symbol]:
			v = in.Args[0]
		default:
			if in.Op == ir.OpCall && in.Callee != nil && (in.Callee.Symbol == symDartMapValues || in.Callee.Symbol == symDartMapEntries) {
				return nil
			}
			return v
		}
	}
	return nil
}
