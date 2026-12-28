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
	v := s.elementOwner(in)
	if v == nil {
		return nil
	}
	whole := append([]Loc(nil), s.locs(v)...)
	return s.elemRefLocs(suffix(append(whole, s.pointeeOfInterface(v)...), "[]"))
}

// elementOwner is the operand that the result of the call is an element of. A model says it (`recv[] -> result`). A call
// of a member of a container of an SDK that has no model is a guess (the result may come from anything that went in):
// an element of the receiver is one of those.
func (s *state) elementOwner(in *sg.Instr) *sg.Value {
	if in.Callee == nil {
		return nil
	}
	sym := in.Callee.Symbol
	if sel, ok := s.eng.elementResults[sym]; ok {
		if i := sel.Operand(in.Recv() != nil); i >= 0 && i < len(in.Args) {
			return in.Args[i]
		}
		return nil
	}
	recv := in.Recv()
	if recv == nil || recv.Class != ir.ClassContainer || len(s.eng.rules.Propagators[sym]) > 0 || !ir.MayRunSDKImpl(sym, recv.Type) {
		return nil
	}
	return recv
}
