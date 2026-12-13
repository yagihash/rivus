package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write through a pointer that is an element of a container that a call returned (`vs := slices.Collect(maps.Values(m));
// vs[0].f = s`; m["k"].f is read after). In Go the analysis does not follow what a returned pointer points to back to the
// place it was taken from (the call gave a copy of the elements, whose pointers are not told to be the ones in the map), so
// the write does not reach a read of the original. The flow is not found; the store says so, so that the miss is not silent.

const elemPtrStoreDetail = "the written pointer is an element of a container that a call returned: what it points to is not followed back to the place the pointer was taken from, so a read of the original does not see this write"

// returnedElemPtr reports whether the pointer is an element read (a list, a map) of a value that a call of a function
// returned.
func returnedElemPtr(v *sg.Value) bool {
	if v == nil || v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpIndexLoad || len(v.Instr.Args) == 0 {
		return false
	}
	c := v.Instr.Args[0]
	for i := 0; i < 4 && c != nil && c.Kind == sg.KResult && c.Instr != nil && c.Instr.Op == ir.OpCopy && len(c.Instr.Args) == 1; i++ {
		c = c.Instr.Args[0]
	}
	if c == nil || c.Kind != sg.KResult || c.Instr == nil || c.Instr.Op != ir.OpCall || c.Instr.Callee == nil {
		return false
	}
	return builtinName(c.Instr) == ""
}

// noteElemPtrStore says it at a store of a value that carries something into a field of such a pointer.
func (s *state) noteElemPtrStore(in *sg.Instr) {
	if !s.isGo || !returnedElemPtr(in.Args[0]) || len(s.flatten(s.locs(in.Args[1]))) == 0 {
		return
	}
	s.newNote(in, KindContainerImprecision, elemPtrStoreDetail, "")
}
