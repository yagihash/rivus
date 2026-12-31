package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The address of an element can also be held, and the key field written through it later: `h := hold{&q[i]}; h.p.k = 2`, where
// the store of the field has no address of an element in sight. It is not followed from one to the other. A type is given up
// when both are found anywhere in the program:
//   - an address of an element of it is held: used in another way than to read or write through it at once (stored, returned,
//     given to a call, taken by a closure or a phi);
//   - its key field is stored through a pointer that may be such an address: any pointer but a variable of the function (an
//     alloc is its own object, and an element is a copy of it).
//
// Go only: the other languages with cells of keys have no such address (Dart), or are looked at by dropRustKeyWrites.

type heldElems struct {
	held    map[elemName]bool
	written map[elemName]bool
}

func (h *heldElems) see(out *keyIndexes, in *sg.Instr, uses map[*sg.Value][]*sg.Instr) {
	switch in.Op {
	case ir.OpAddrOf:
		if len(in.Dsts) != 1 {
			return
		}
		if _, _, at, ok := elemAt(in.Dsts[0], uses); ok && len(out.fields[out.elem(at)]) > 0 && isHeld(in.Dsts[0], uses) {
			h.held[out.elem(at)] = true
		}
	case ir.OpFieldStore:
		if in.IR == nil || len(in.Args) != 2 || in.Args[0] == nil {
			return
		}
		base := throughCopies(in.Args[0])
		if base.Instr != nil && base.Instr.Op == ir.OpAlloc {
			return
		}
		if typ := out.elem(base.Type); slices.Contains(out.fields[typ], in.IR.Field) {
			h.written[typ] = true
		}
	}
}

// isHeld says whether the address v is used in another way than to read or write what it points to (or to take the address of
// a field of it).
func isHeld(v *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	for _, u := range uses[v] {
		switch u.Op {
		case ir.OpFieldLoad, ir.OpLoad, ir.OpAddrOf:
		case ir.OpFieldStore, ir.OpStore:
			if len(u.Args) != 2 || u.Args[1] == v {
				return true
			}
		case ir.OpCopy:
			if len(u.Dsts) != 1 || isHeld(u.Dsts[0], uses) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

// drop gives up the types that have both.
func (h *heldElems) drop(out *keyIndexes) {
	for typ := range h.held {
		if h.written[typ] {
			dropKeyType(out, typ)
		}
	}
}
