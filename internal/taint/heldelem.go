package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The pointers that a container of Rust's std holds (`vec![&mut a]`, `[&mut a]`, `Box::new(&mut a)`, `v.push(&mut a)`).
//
// The element of a list is conflated with the list's own cell by the models of std (an alias flow hands back the storage of the
// container: `index_mut(&mut rs, 0)` is the cell of rs), so a pointer stored as an element ("<array>/[]") is held by the container's
// cell as well, and a container that was built from the array (a Vec made of the box `vec!` fills, a cell that holds that Vec)
// holds it too. A write through a pointer that is taken out of the container then goes to the variable the pointer points to
// (a pointer_alias hop: the pointer is one of those that the container holds, whichever of them it is).

// heldElemRust says whether the function is Rust's (a closure environment is the sign of it, as everywhere in ptrcells.go).
func (s *state) heldElemRust() bool {
	return s.fn != nil && s.eng.prog.HasEnv && !isDartFunc(s.fn.ID)
}

// isElemContainer says whether the root is a container that holds elements (an array or a Vec).
func isElemContainer(l Loc) bool {
	return l.Path == "" && l.Root.V != nil && l.Root.V.Class == ir.ClassContainer
}

// heldElemCalls are the calls of the library that hand a container's pointers on: to the iterator or the Vec made of it, to the element
// taken out (the result holds the pointers of its argument), or into the container (push: the container holds the pointer given).
// Their models move taint, and the alias flow of some of them hands the storage on but not the pointers it holds.
var heldElemCalls = map[string]bool{
	"std::iter::IntoIterator::into_iter":          true,
	"std::iter::Iterator::next":                   true,
	"std::iter::DoubleEndedIterator::next_back":   true,
	"std::ops::IndexMut::index_mut":               true,
	"std::ops::Index::index":                      true,
	"std::vec::Vec::pop":                          true,
	"std::vec::Vec::get_mut":                      true,
	"std::vec::Vec::last_mut":                     true,
	"std::vec::Vec::first_mut":                    true,
	"std::slice::into_vec":                        true,
	"std::boxed::box_assume_init_into_vec_unsafe": true,
	"std::slice::iter_mut":                        true,
	"std::option::Option::unwrap":                 true,
	"std::option::Option::expect":                 true,
	"std::boxed::Box::new":                        true,
	"std::vec::Vec::push":                         true,
}

func isHeldElemCall(in *sg.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && heldElemCalls[in.Callee.Symbol] && len(in.Args) >= 1
}

// seedsHeldElem says whether the instruction puts a pointer into a container: an element of an array, a push, a box. A function
// without one holds no pointer in a container, and the calls above need no look.
func seedsHeldElem(in *sg.Instr) bool {
	switch in.Op {
	case ir.OpIndexStore:
		return len(in.Args) >= 3 && isMutRef(in.Args[2])
	case ir.OpCall:
		if in.Callee == nil {
			return false
		}
		switch in.Callee.Symbol {
		case "std::vec::Vec::push":
			return len(in.Args) >= 2 && isMutRef(in.Args[1])
		case "std::boxed::Box::new":
			return len(in.Args) >= 1 && isMutRef(in.Args[0])
		}
	}
	return false
}

// heldElemAliases adds to ptrAlias the pointers that containers hold, from what is known now, and reports whether something was added:
//   - the element slot "<container>/[]" of a container stands for the container's own cell;
//   - a cell that points to such a container (the box that `vec!` makes holds the array in its value) holds the pointers of its elements.
func (s *state) heldElemAliases() bool {
	if !s.heldElemRust() {
		return false
	}
	changed := false
	type pair struct{ slot, t Loc }
	var adds []pair
	for slot, ts := range s.ptrAlias {
		if strings.HasSuffix(slot.Path, "/[]") && isElemContainer(Loc{slot.Root, ""}) {
			for t := range ts {
				adds = append(adds, pair{Loc{slot.Root, strings.TrimSuffix(slot.Path, "/[]")}, t})
			}
		}
		for r := range ts {
			if !isElemContainer(r) {
				continue
			}
			for t := range s.ptrAlias[r] {
				adds = append(adds, pair{Loc{slot.Root, ""}, t})
			}
		}
	}
	for _, in := range s.heldCalls {
		if in.Callee.Symbol == "std::vec::Vec::push" {
			// the container holds the pointer that it is given
			if len(in.Args) >= 2 && isMutRef(in.Args[1]) {
				for _, d := range s.locs(in.Args[0]) {
					for _, t := range s.locs(in.Args[1]) {
						adds = append(adds, pair{d, t}, pair{Loc{d.Root, pathJoin(d.Path, "*")}, t})
					}
				}
			}
			continue
		}
		if len(in.Dsts) == 0 {
			continue
		}
		dsts := s.locs(in.Dsts[0])
		if in.Callee.Symbol == "std::boxed::Box::new" {
			// a box that is made of a pointer holds it
			if isMutRef(in.Args[0]) {
				for _, d := range dsts {
					for _, t := range s.locs(in.Args[0]) {
						adds = append(adds, pair{d, t})
					}
				}
			}
			continue
		}
		for _, src := range s.locs(in.Args[0]) {
			for t := range s.ptrAlias[src] {
				for _, d := range dsts {
					adds = append(adds, pair{d, t})
				}
			}
		}
	}
	for _, a := range adds {
		if s.addAlias(a.slot, a.t) {
			changed = true
		}
	}
	return changed
}

// payloadSteps are the steps into the payload of an Option or a Result.
var payloadSteps = []string{"/Some.0", "/Ok.0"}

// isMutRef says whether the value is a `&mut` (Rust): the reference that a write through it lands at the place it was taken from. Only
// these are followed in a container; a `&str` or a `Box` in a Vec is no variable that a write reaches.
func isMutRef(v *sg.Value) bool {
	return pointerLike(v) && strings.HasPrefix(string(v.Type), "&mut ")
}
