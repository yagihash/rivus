package taint

import (
	"sort"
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
	return s.fn != nil && s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart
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
		return len(in.Args) >= 3 && (isMutRef(in.Args[2]) || isHeldStruct(in.Args[2]) || isBox(in.Args[2]))
	case ir.OpCall:
		if in.Callee == nil {
			return false
		}
		switch in.Callee.Symbol {
		case "std::vec::Vec::push":
			return len(in.Args) >= 2 && (isMutRef(in.Args[1]) || isHeldStruct(in.Args[1]) || isBox(in.Args[1]))
		case "std::boxed::Box::new":
			return len(in.Args) >= 1 && (isMutRef(in.Args[0]) || isHeldStruct(in.Args[0]))
		}
	}
	return false
}

// seedsRcElem says whether the instruction puts the result of a call that hands back the storage of its argument (the clone of an `Rc`) into a
// container (`v.push(seen.clone())`): the container holds the clone, which is the same storage as the original.
func (s *state) seedsRcElem(in *sg.Instr) bool {
	switch in.Op {
	case ir.OpIndexStore:
		return len(in.Args) >= 3 && fromAliasCall(s, in.Args[2])
	case ir.OpCall:
		return in.Callee != nil && in.Callee.Symbol == "std::vec::Vec::push" && len(in.Args) >= 2 && (fromAliasCall(s, in.Args[1]) || isTuple(in.Args[1]))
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
		if i := strings.Index(slot.Path, "/[]/"); i >= 0 && isElemContainer(Loc{slot.Root, ""}) {
			// a field of the struct that an element holds is a field of the container's own cell as well
			for t := range ts {
				adds = append(adds, pair{Loc{slot.Root, slot.Path[:i] + slot.Path[i+3:]}, t})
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
		for r := range ts {
			if slot.Path != "" || !isElemContainer(r) || r.Root == slot.Root {
				continue
			}
			// the pointers that the fields of the elements hold are held by the same fields of the cell that points to the container (the cell itself: a path that grew on every turn between two
			// cells that point to each other would not end)
			for slot2, ts2 := range s.ptrAlias {
				if slot2.Root != r.Root || slot2.Path == "" {
					continue
				}
				for t := range ts2 {
					adds = append(adds, pair{Loc{slot.Root, slot.Path + slot2.Path}, t})
				}
			}
		}
	}
	for _, in := range s.heldCalls {
		if in.Callee.Symbol == "std::vec::Vec::push" && len(in.Args) >= 2 && isTuple(in.Args[1]) {
			// a pair that holds the clone of an `Rc` (`v.push((topic, seen.clone()))`): the element of the container holds the clone in the same field
			for _, d := range s.pushedCells(in.Args[0]) {
				for _, src := range append(s.locs(in.Args[1])[:len(s.locs(in.Args[1])):len(s.locs(in.Args[1]))], s.copyOrigins(in.Args[1])...) {
					for slot, ts := range s.ptrAlias {
						if slot.Root != src.Root || slot.Path == src.Path || !pathHasPrefix(slot.Path, src.Path) {
							continue
						}
						if !holdsAliasCall(s, ts) && !holdsRc(ts) {
							continue
						}
						for t := range ts {
							adds = append(adds, pair{Loc{d.Root, d.Path + "/[]" + slot.Path[len(src.Path):]}, t})
						}
					}
				}
			}
			continue
		}
		if in.Callee.Symbol == "std::vec::Vec::push" && len(in.Args) >= 2 && (isHeldStruct(in.Args[1]) || isBox(in.Args[1])) {
			// the pointers that the fields of a struct hold are held by the field of an element of the container
			for _, d := range s.containerCells(in.Args[0]) {
				for _, src := range s.locs(in.Args[1]) {
					for slot, ts := range s.ptrAlias {
						if slot.Root != src.Root || !pathHasPrefix(slot.Path, src.Path) {
							continue
						}
						for t := range ts {
							adds = append(adds, pair{Loc{d.Root, d.Path + "/[]" + slot.Path[len(src.Path):]}, t})
						}
					}
				}
			}
			continue
		}
		if in.Callee.Symbol == "std::vec::Vec::push" && len(in.Args) >= 2 && fromAliasCall(s, in.Args[1]) {
			// the element is the clone of an `Rc`: the container's cell holds the clone, which is the same storage as the original (aliasHeld)
			for _, d := range s.containerCells(in.Args[0]) {
				for _, t := range s.locs(in.Args[1]) {
					adds = append(adds, pair{Loc{d.Root, d.Path + "/[]"}, t})
				}
			}
			continue
		}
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
			// the pointers that the fields of the structs in the container hold are held by the same fields of what is made of it
			for _, c := range s.reachContainers(src) {
				for slot, ts := range s.ptrAlias {
					if slot.Root != c.Root || slot.Path == "" {
						continue
					}
					for _, d := range dsts {
						for t := range ts {
							adds = append(adds, pair{Loc{d.Root, d.Path + slot.Path}, t})
						}
					}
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

// isHeldStruct says whether the value is a struct (Rust) that is put into a container whole: it may hold a `&mut` in a field, and
// a write through the field of an element is a write to the variable that the reference was taken from.
func isHeldStruct(v *sg.Value) bool {
	return v != nil && v.Kind != sg.KConst && v.Kind != sg.KUndef && v.Class == ir.ClassStruct && !strings.HasPrefix(string(v.Type), "(")
}

// isRc says whether the value is an `Rc` or an `Arc` (Rust): a pointer to storage that its clones share.
func isRc(v *sg.Value) bool {
	return pointerLike(v) && v.Kind != sg.KConst && v.Kind != sg.KUndef && (strings.HasPrefix(string(v.Type), "std::rc::Rc") || strings.HasPrefix(string(v.Type), "std::sync::Arc"))
}

// holdsRc says whether one of the cells is the whole of an `Rc` or an `Arc`: in a function that is given one (`subscribe(&mut self, h: Rc<_>)`)
// it is not known whether it is a clone, and a caller that knows says it (aliasHeld).
func holdsRc(targets map[Loc]struct{}) bool {
	for t := range targets {
		if t.Path == "" && isRc(t.Root.V) {
			return true
		}
	}
	return false
}

// isTuple says whether the value is a tuple (Rust) that is not a constant.
func isTuple(v *sg.Value) bool {
	return v != nil && v.Kind != sg.KConst && v.Kind != sg.KUndef && v.Class == ir.ClassStruct && strings.HasPrefix(string(v.Type), "(")
}

// isBox says whether the value is a `Box` (Rust), whatever it holds: a box shares the cell of what it was made of, so the pointers
// that a struct inside it holds are held by the box as well, and a container that the box is put into holds them in its element.
// The type of the value does not say what is inside, and a box of a number holds no pointer to share, so nothing is lost by it.
func isBox(v *sg.Value) bool {
	return pointerLike(v) && v.Kind != sg.KConst && v.Kind != sg.KUndef && strings.HasPrefix(string(v.Type), "std::boxed::Box")
}

// pushedCells are the cells that a `push` puts an element into: the containers that the value is, or points to, and the cells that it
// is, for a function that pushes into the Vec field of the struct it is given (`self.subs.push(..)`, where no container is known).
func (s *state) pushedCells(v *sg.Value) []Loc {
	out := s.containerCells(v)
	if len(out) > 0 {
		return out
	}
	return s.locs(v)
}

// containerCells are the cells of the containers that the value is, or points to.
func (s *state) containerCells(v *sg.Value) []Loc {
	var out []Loc
	for _, d := range s.locs(v) {
		if isElemContainer(d) {
			out = append(out, d)
		}
		for t := range s.ptrAlias[d] {
			if isElemContainer(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// wildIdx makes "[]" of each "[k]" in the path.
func wildIdx(p string) string {
	if !hasIdxSeg(p) {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isIdxSeg(seg) {
			b.WriteString("/[]")
		} else {
			b.WriteString(p[i:end])
		}
		i = end
	}
	return b.String()
}

// reachContainers are the cells of the containers that the cell is, or reaches through the pointers that it holds (a box that holds an
// array, a pointer to a Vec), up to a few steps.
func (s *state) reachContainers(l Loc) []Loc {
	var out []Loc
	seen := map[Loc]bool{l: true}
	work := []Loc{l}
	for depth := 0; depth < 4 && len(work) > 0; depth++ {
		var next []Loc
		for _, c := range work {
			if isElemContainer(c) && c != l {
				out = append(out, c)
			}
			for slot, ts := range s.ptrAlias {
				if slot.Root != c.Root || !pathHasPrefix(slot.Path, c.Path) {
					continue
				}
				for t := range ts {
					if !seen[t] {
						seen[t] = true
						next = append(next, t)
					}
				}
			}
		}
		work = next
	}
	if isElemContainer(l) {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return s.lessLoc(out[i], out[j]) })
	return out
}

// iterElemStep is the step that a walk over a container's elements (`iter_mut`, then `next`) leaves in a path: the payload of the Option
// that `next` returns, and the pointer in it followed.
const iterElemStep = "/Some.0/*"

// elemOfIter are the places that a path through the element of an iterator over a container is also a path of: the cell is a container, or
// holds a pointer to one, and the step into the element is dropped (the container's own cell stands for its elements).
func (s *state) elemOfIter(c Loc) []Loc {
	var out []Loc
	for from := 0; ; {
		i := strings.Index(c.Path[from:], iterElemStep)
		if i < 0 {
			return out
		}
		i += from
		from = i + len(iterElemStep)
		if from < len(c.Path) && c.Path[from] != '/' {
			continue
		}
		if !s.holdsContainer(Loc{c.Root, c.Path[:i]}) {
			continue
		}
		out = append(out, Loc{c.Root, c.Path[:i] + c.Path[from:]})
	}
}

// holdsContainer says whether the cell is a container, or points to one.
func (s *state) holdsContainer(l Loc) bool {
	if isElemContainer(l) {
		return true
	}
	for t := range s.ptrAlias[l] {
		if isElemContainer(t) {
			return true
		}
	}
	return false
}
