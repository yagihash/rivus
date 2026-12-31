package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A call that hands out an element of a container (`l.first`, `it.current`, slices.MaxFunc) gives, when the element is a
// reference, the object that the container holds. The move of a model (or the guess) copies the taint of the operand
// to the result, which is enough for the value itself; a field that a caller filled in the object is found only through
// the element's own places, as after a read by index (`l[0].a`).

// elementResultLocs are those places for the pointer that the call returns: nothing when the call hands out no element.
func (s *state) elementResultLocs(in *sg.Instr) []Loc {
	return s.elemRefLocs(s.elementResultSlots(in))
}

// elementResultSlots are the element cells of the containers that the result of the call is an element of. splitAlias
// reads them too, so that what a write through the result reaches by aliasing is what elementResultLocs added.
func (s *state) elementResultSlots(in *sg.Instr) []Loc {
	var slots []Loc
	for _, v := range s.elementOwners(in) {
		whole := append([]Loc(nil), s.locs(v)...)
		slots = append(slots, suffix(append(whole, s.pointeeOfInterface(v)...), "[]")...)
		// an element of `m.values` (or of a list made of it) is the object that the map holds, not one of the view
		if m := mapValuesOwner(v); m != nil {
			slots = append(slots, suffix(s.locs(m), "[]")...)
		}
	}
	return slots
}

// elementOwners are the operands that the result of the call is an element of. A model says them (`recv[] -> result`). A
// call of a member of a container of an SDK that has no model is a guess (the result may come from anything that went
// in): an element of the receiver is one of those.
func (s *state) elementOwners(in *sg.Instr) []*sg.Value {
	if in.Callee == nil {
		return nil
	}
	sym := in.Callee.Symbol
	if sels, ok := s.eng.elementResults[sym]; ok {
		var out []*sg.Value
		for _, sel := range sels {
			if i := sel.Operand(in.Recv() != nil); i >= 0 && i < len(in.Args) {
				out = append(out, in.Args[i])
			}
		}
		return out
	}
	recv := in.Recv()
	if recv == nil || recv.Class != ir.ClassContainer || len(s.eng.rules.Propagators[sym]) > 0 || !ir.MayRunSDKImpl(sym, recv.Type) {
		return nil
	}
	return []*sg.Value{recv}
}
