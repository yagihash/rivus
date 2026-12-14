package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write through a `&mut` that a container of Rust's std holds (`let rs = vec![&mut a]; for r in rs { r.f = s }`; `rs[0].f = s`, `rs.pop()`,
// `Box::new(&mut a)`), taken out again by a call of the library. The IR keeps the alias (the element is a pointer to `a`), but the analysis
// does not record the pointers that a container holds (elemPointees), and the models of the calls that take the element out move taint and
// not the place the pointer points to: the write lands in a copy in the container's cell, and a read of `a` does not see it. Following the
// pointee through the models would change what is found in every Rust program, so for now the store says it, and the miss is not silent
// (fixed cases: testdata/rust-flow/src/held_ref.rs and held_reference of elem_field.rs). No finding is added: it is a note only.

const heldRefStoreDetail = "the written pointer is a `&mut` that a container (a Vec, an array, a Box) holds, taken out by a call of the library: the place it points to is not followed through the call, so a read of the variable it was taken from does not see this write"

// heldRefTakers are the calls of the library that hand back an element of a container (or the box's content); heldRefPassThrough hand
// back what they were given, unwrapped.
var (
	heldRefTakers = map[string]bool{
		"std::iter::Iterator::next":                 true,
		"std::iter::DoubleEndedIterator::next_back": true,
		"std::ops::IndexMut::index_mut":             true,
		"std::ops::Index::index":                    true,
		"std::vec::Vec::pop":                        true,
		"std::boxed::Box::new":                      true,
		"std::vec::Vec::get_mut":                    true,
		"std::vec::Vec::last_mut":                   true,
		"std::vec::Vec::first_mut":                  true,
	}
	heldRefPassThrough = map[string]bool{
		"std::option::Option::unwrap": true,
		"std::option::Option::expect": true,
	}
)

// heldRefElemType reports whether the callee's own name has a `&mut` as a type argument: the container (or the iterator, or the box) holds
// references.
func heldRefElemType(f ir.FuncID) bool {
	s := string(f)
	for _, p := range []string{"<&mut ", "[&mut ", ", &mut "} {
		if strings.Contains(s, p) {
			// `<&mut Vec<..> as IntoIterator>` is a reference to a container, not one that holds references: look past the head of the name
			if p == "<&mut " && strings.HasPrefix(s, p) && strings.Count(s, "&mut ") == 1 {
				continue
			}
			return true
		}
	}
	return false
}

// heldRefPointer reports whether the pointer is an element that a call of the library took out of a container of references.
func heldRefPointer(v *sg.Value) bool {
	for i := 0; i < 12 && v != nil && v.Instr != nil && len(v.Instr.Dsts) > 0 && v.Instr.Dsts[0] == v; i++ {
		in := v.Instr
		switch {
		case (in.Op == ir.OpCopy || in.Op == ir.OpConvert || in.Op == ir.OpLoad || in.Op == ir.OpFieldLoad) && len(in.Args) >= 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && in.Callee != nil && len(in.Args) >= 1:
			if heldRefTakers[in.Callee.Symbol] {
				return heldRefElemType(in.Callee.Func)
			}
			if !heldRefPassThrough[in.Callee.Symbol] {
				return false
			}
			v = in.Args[0]
		default:
			return false
		}
	}
	return false
}

// noteHeldRefStore says it at a store of a value that carries something through such a pointer. Rust only (HasEnv).
func (s *state) noteHeldRefStore(in *sg.Instr, val *sg.Value) {
	if !s.eng.prog.HasEnv || isDartFunc(s.fn.ID) || !heldRefPointer(in.Args[0]) || len(s.flatten(s.locs(val))) == 0 {
		return
	}
	s.newNote(in, KindPointerAlias, heldRefStoreDetail, "")
}
