package taint

import (
	"slices"
	"strings"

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
// The address of the key field itself (`p := &q[i].k; *p = 2`, `set(&q[i].k)`) is a write that no store of a field shows. Where
// it is used in any other way than to read what it points to, it counts as a write of the key field: of an element, or through a
// pointer that may be the address of one.
//
// A pointer to an element, or to a slice or an array of elements, that is converted to an interface or to unsafe.Pointer can be
// written with no store in sight at all (json.Unmarshal(b, &q[i]), a row of a model that says nothing of the key): the type
// is given up. A pointer to one variable of the function is left out, as above. What the data of the pointed value reaches (the
// elements of a slice in a struct or in a slice) is given up with it: the Go extractor tells that, with the types
// (ir.BoxedWrite).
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
		h.seeKeyAddr(out, in, uses)
		if at, ok := elemPlace(in.Dsts[0], uses); ok && len(out.fields[out.elem(at)]) > 0 && isHeld(in.Dsts[0], uses) {
			h.held[out.elem(at)] = true
		}
	case ir.OpConvert:
		h.seeBoxed(out, in)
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

// seeBoxed looks at a conversion after which a write through the pointer shows as no instruction.
func (h *heldElems) seeBoxed(out *keyIndexes, in *sg.Instr) {
	if in.IR == nil || len(in.Args) != 1 || in.Args[0] == nil || in.IR.Operator != "make_interface" && (len(in.Dsts) != 1 || in.Dsts[0].Type != "unsafe.Pointer") {
		return
	}
	v := throughCopies(in.Args[0])
	t, pointer := strings.CutPrefix(out.canon.Canon(string(v.Type)), "*")
	if !pointer {
		return
	}
	elem := containerElem(ir.TypeID(t))
	if elem == "" {
		if v.Instr != nil && v.Instr.Op == ir.OpAlloc {
			return
		}
		elem = ir.TypeID(t)
	}
	if typ := out.elem(elem); len(out.fields[typ]) > 0 {
		h.held[typ], h.written[typ] = true, true
	}
}

// seeBoxedData takes what the data of the converted pointers reaches (ir.BoxedWrite).
func (h *heldElems) seeBoxedData(out *keyIndexes) {
	for _, w := range out.boxed {
		if typ := out.elem(w.Type); len(out.fields[typ]) > 0 {
			h.written[typ] = true
			if w.Held {
				h.held[typ] = true
			}
		}
	}
}

// seeKeyAddr looks at the address of a field: that of the key field of a type, taken of what is no variable of the function, is
// a write of it unless it is only read through.
func (h *heldElems) seeKeyAddr(out *keyIndexes, in *sg.Instr, uses map[*sg.Value][]*sg.Instr) {
	if in.IR == nil || in.IR.Global != "" || len(in.Args) != 1 || in.Args[0] == nil || len(in.IR.Path) != 1 || in.IR.Path[0].Kind != ir.StepField {
		return
	}
	base := throughCopies(in.Args[0])
	if base.Instr != nil && base.Instr.Op == ir.OpAlloc {
		return // a variable of the function is its own object: an element is a copy of it
	}
	typ := out.elem(base.Type)
	if !slices.Contains(out.fields[typ], in.IR.Path[0].Field) || keyAddrOnlyRead(in.Dsts[0], uses) {
		return
	}
	if _, ok := elemPlace(base, uses); ok {
		h.held[typ] = true
	}
	h.written[typ] = true
}

// keyAddrOnlyRead says whether nothing but loads use the address v.
func keyAddrOnlyRead(v *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	return !slices.ContainsFunc(uses[v], func(u *sg.Instr) bool { return u.Op != ir.OpLoad })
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
