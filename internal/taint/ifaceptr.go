package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"iter"
	"slices"
	"strings"
)

// A pointer inside an interface value (Go).
//
// make_interface of a pointer copies what the pointer points to below "/*" of the interface value
// (convert), so a function that is given the interface value, and writes to it (`fmt.Fprint(w, s)`
// with `w io.Writer`, `s.Set(v)` with a pointer receiver), writes to the interface value's cells: the
// copy. What the caller reads is the original (`b.String()`, `b.v`), which the write did not reach.
// ifacePointers finds the pointers an interface value was made of, right there, so that the caller
// applies the write to what they point to as well.
//
// A struct or an array put into an interface by value is a copy of it, followed as the other copies of a struct are
// (loadCopies, copyOf): only what is written through a pointer in it is written to what the original points to.

// ifacePointers lists the pointers that the interface value v was made of: through make_interface of a
// pointer, a copy, change_interface and a φ (every branch of it). It is empty when v is not an interface
// value or its pointer is not known here (a parameter: the function's own summary says the write of its
// parameter).
//
// Each value is walked once, which bounds the walk; no pointer is left out, since a write that does not
// reach one of them is a flow lost with no note.
func ifacePointers(v *sg.Value) []*sg.Value {
	if v == nil || pointerLike(v) {
		return nil
	}
	return slices.DeleteFunc(collectIfacePointers(v, map[*sg.Value]bool{}, nil), func(p *sg.Value) bool { return !pointerLike(p) })
}

// ifaceParams are the parameters of an interface type that the value v may be (Go). The pointer that a caller put in one
// is not known here: a write to what it refers to is said below the parameter's "/*".
func (s *state) ifaceParams(v *sg.Value) []*sg.Value {
	if !s.isGo || v == nil || v.Class != ir.ClassInterface {
		return nil
	}
	return slices.DeleteFunc(collectIfacePointers(v, map[*sg.Value]bool{}, nil), func(p *sg.Value) bool { return p.Kind != sg.KParam })
}

// collectIfacePointers walks the interface value v for ifacePointers and ifaceParams: it adds the pointers that v was made
// of, the interface parameters that it may be, and what else it may be, which is not followed (heldFollowed).
func collectIfacePointers(v *sg.Value, seen map[*sg.Value]bool, out []*sg.Value) []*sg.Value {
	if v != nil && v.Kind == sg.KParam && v.Class == ir.ClassInterface && !seen[v] {
		seen[v] = true
		return append(out, v)
	}
	if v == nil || v.Kind == sg.KConst || seen[v] {
		return out
	}
	if (v.Kind != sg.KResult && v.Kind != sg.KPhi) || v.Instr == nil {
		return append(out, v)
	}
	seen[v] = true
	in := v.Instr
	switch in.Op {
	case sg.OpPhi, ir.OpCopy:
		for _, a := range in.Args {
			out = collectIfacePointers(a, seen, out)
		}
	case ir.OpConvert:
		if in.IR == nil || len(in.Args) != 1 {
			return out
		}
		switch in.IR.Operator {
		case "make_interface":
			switch {
			case pointerLike(in.Args[0]):
				out = append(out, in.Args[0])
			case madeOfStruct(v):
				out = append(out, v) // the box itself: its cells are a copy of the struct (ifaceBoxes)
			}
		case "change_interface", "convert": // convert: between interfaces of the same methods
			out = collectIfacePointers(in.Args[0], seen, out)
		}
	default:
		out = append(out, v)
	}
	return out
}

// madeOfStruct says whether v is an interface value that was made of a struct or an array, right there.
func madeOfStruct(v *sg.Value) bool {
	return v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpConvert && v.Instr.IR != nil && v.Instr.IR.Operator == "make_interface" &&
		len(v.Instr.Args) == 1 && v.Instr.Args[0].Class == ir.ClassStruct
}

// boxedStruct says whether the instruction puts a struct or an array that may hold a pointer into an interface value
// (Go). The interface value holds a copy of it (loadCopies): what is written through a pointer in the copy is written through
// the pointer in the original, and what is written to a field of the copy itself is not.
func (s *state) boxedStruct(in *sg.Instr) bool {
	return len(in.Dsts) > 0 && madeOfStruct(in.Dsts[0]) && s.mayHoldPointer(in.Args[0])
}

// ifaceBoxes are the interface values that v may be that were made of a struct (boxedStruct).
func (s *state) ifaceBoxes(v *sg.Value) []*sg.Value {
	if !s.isGo || v == nil || v.Class != ir.ClassInterface {
		return nil
	}
	return slices.DeleteFunc(collectIfacePointers(v, map[*sg.Value]bool{}, nil), func(p *sg.Value) bool {
		return !madeOfStruct(p) || !s.mayHoldPointer(p.Instr.Args[0])
	})
}

// holdsBox says whether the cell holds an interface value made of a struct (boxedStruct): it was stored there, or the
// cell is a copy of one that it was stored into.
func (s *state) holdsBox(l Loc) bool {
	for c := range s.copiedBack(l) {
		if v := c.Root.V; c.Path == "" && madeOfStruct(v) && s.mayHoldPointer(v.Instr.Args[0]) {
			return true
		}
	}
	return false
}

// copiedBack are l and the cells that it is a copy of, through any number of copies (copyOf): of the whole of it, or of a
// part above it. A write to such a cell of the copy is not one to the original; only where a value in it came from is.
func (s *state) copiedBack(l Loc) iter.Seq[Loc] {
	return func(yield func(Loc) bool) {
		seen := map[Loc]bool{l: true}
		for work := []Loc{l}; len(work) > 0; {
			c := work[len(work)-1]
			work = work[:len(work)-1]
			if !yield(c) {
				return
			}
			for i := 0; i <= len(c.Path); i++ {
				if i < len(c.Path) && c.Path[i] != '/' {
					continue
				}
				for _, src := range s.copyOf[Loc{c.Root, c.Path[:i]}] {
					next := Loc{src.Root, src.Path + c.Path[i:]}
					next.Path, _ = s.trunc(next.Root, next.Path, s.k()) // a path that grows round a loop of copies is cut: the walk ends
					if !seen[next] {
						seen[next] = true
						work = append(work, next)
					}
				}
			}
		}
	}
}

// ifaceTargets are the cells that a write at path (of the callee's parameter that holds the interface
// value v) is also a write at: the cells that the pointers inside v point to. The path is the one of the
// pointer's target: the "/*" that the interface value keeps it below is left out.
func (s *state) ifaceTargets(v *sg.Value, path string) []Loc {
	made, slotted := s.ifaceTargetParts(v, path)
	return append(made, slotted...)
}

// ifaceTargetParts are the cells of ifaceTargets in two parts: what the pointers that v was made of point to (and the
// boxes it was made of), and what is reached through the cells that it was loaded out of (ifaceSlots).
func (s *state) ifaceTargetParts(v *sg.Value, path string) (made, slotted []Loc) {
	ptrs := ifacePointers(v)
	slots := s.ifaceSlots(v)
	// a value loaded through an address: only an any, as for the writes of a model (loadedPointees). A callee's write to a
	// named interface (an error read through a pointer) would be said by every caller, and costs much work.
	loaded := len(slots) > 0 && loadedValue(v).Instr.Op == ir.OpLoad
	if loaded && !isAny(v.Type) {
		slots = nil
	}
	boxes := s.ifaceBoxes(v)
	if len(ptrs) == 0 && len(slots) == 0 && len(boxes) == 0 {
		return nil, nil
	}
	held := s.ifaceHeld(slots)
	if len(path) >= 2 && path[0] == '/' && path[1] == '*' && (len(path) == 2 || path[2] == '/') {
		path = path[2:]
	}
	for _, p := range ptrs {
		for _, l := range s.writeLocs(p) {
			made = append(made, Loc{l.Root, l.Path + path})
		}
	}
	if throughPointer(path) {
		for _, b := range boxes {
			// v itself is written by the caller of this (writeLocs); a box behind a φ or a conversion is not
			for _, l := range s.writeLocs(b) {
				if b != v {
					made = append(made, Loc{l.Root, l.Path + path})
				}
			}
		}
	}
	for _, l := range held {
		slotted = append(slotted, Loc{l.Root, l.Path + path})
	}
	// the pointer is held in the cell: a function that is given the cell (a parameter) says the write below its "/*", and its caller
	// knows where the pointer in it points to (ptrAlias, mirror)
	for _, l := range slots {
		if throughPointer(path) && s.holdsBox(l) {
			slotted = append(slotted, Loc{l.Root, l.Path + path}) // the cell holds a copy of the struct (copyOf)
		}
		if !strings.HasSuffix(l.Path, "/[]") && !loaded && !s.fromFilledField(v) {
			continue // a field: the cells below it are the object it holds, and every candidate of the call writes to its own (a field of a parameter: noteParamFieldWrite)
		}
		slotted = append(slotted, Loc{l.Root, l.Path + "/*" + path})
	}
	return made, slotted
}

// locsOf is the set of the cells ls.
func locsOf(ls []Loc) map[Loc]bool {
	set := make(map[Loc]bool, len(ls))
	for _, l := range ls {
		set[l] = true
	}
	return set
}

// ifaceSlots are the cells that the interface value v was loaded out of: a variable through its address, a field, an element,
// a receive from a channel, the step of a range, or an element that a call returned (returnedSlots).
func (s *state) ifaceSlots(v *sg.Value) []Loc {
	if v == nil || v.Class != ir.ClassInterface || v.Kind != sg.KResult || v.Instr == nil || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart || s.eng.prog.HasEnv {
		return nil
	}
	in := v.Instr
	switch in.Op {
	case ir.OpLoad:
		return s.locs(in.Args[0])
	case ir.OpFieldLoad:
		return suffix(s.locs(in.Args[0]), in.IR.Field)
	case ir.OpIndexLoad:
		return suffix(s.locs(in.Args[0]), "[]")
	case ir.OpCall:
		// what a channel holds are its elements (chanelem.go): a receive is a load of one, as the step of a range is
		if isRangeValue(v) || isChanRecv(in) {
			return suffix(s.locs(in.Args[0]), "[]")
		}
		return s.returnedSlots(v)
	}
	return nil
}

// isRangeValue says whether v is the value that the step of a range gives: an element of what is ranged over, its first
// argument.
func isRangeValue(v *sg.Value) bool {
	in := v.Instr
	return len(in.Dsts) == 3 && in.Dsts[2] == v && in.Callee != nil && (in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS) && len(in.Args) >= 1
}
