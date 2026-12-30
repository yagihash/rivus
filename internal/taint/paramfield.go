package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write through an interface that was loaded from a field of a parameter (Go): `s.i.Put(v)` with s a pointer.
//
// What a caller put in the field is known to the callers only, and the write is not said to them: it is not put below the "/*"
// of the field's cell as for an interface parameter (ifaceTargets), unless the struct also fills the field with an object it
// makes (filledFields). The call has a note in both cases, however many functions may run.

const paramFieldDetail = "a write through an interface held in a field of a parameter or a receiver may not be followed to what a caller put in the field, so a later read of that object may not have what was written (rivus' limit, not the code's)"

// noteParamFieldWrite notes the call cc, whose callee writes to v (what it is passed), where v may have been loaded from a
// field of a parameter, through copies, conversions between interfaces and φ, and the function does not know what is there.
// It is called where data is written.
func (s *state) noteParamFieldWrite(cc *callCtx, v *sg.Value) {
	if v == nil || v.Class != ir.ClassInterface {
		return
	}
	for _, from := range collectIfacePointers(v, map[*sg.Value]bool{}, nil) {
		for _, l := range s.ifaceSlots(from) {
			if s.isParamField(from, l) && !s.knowsHeld(l) {
				s.newNote(cc.in, KindUnsupported, paramFieldDetail, cc.sym)
				return
			}
		}
	}
}
