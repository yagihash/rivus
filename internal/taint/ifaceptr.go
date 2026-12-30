package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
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
			if pointerLike(in.Args[0]) {
				out = append(out, in.Args[0])
			}
		case "change_interface", "convert": // convert: between interfaces of the same methods
			out = collectIfacePointers(in.Args[0], seen, out)
		}
	default:
		out = append(out, v)
	}
	return out
}

// ifaceTargets are the cells that a write at path (of the callee's parameter that holds the interface
// value v) is also a write at: the cells that the pointers inside v point to. The path is the one of the
// pointer's target: the "/*" that the interface value keeps it below is left out.
func (s *state) ifaceTargets(v *sg.Value, path string) []Loc {
	ptrs := ifacePointers(v)
	slots := s.ifaceSlots(v)
	// a value loaded through an address: only an any, as for the writes of a model (loadedPointees). A callee's write to a
	// named interface (an error read through a pointer) would be said by every caller, and costs much work.
	loaded := len(slots) > 0 && loadedValue(v).Instr.Op == ir.OpLoad
	if loaded && !isAny(v.Type) {
		slots = nil
	}
	if len(ptrs) == 0 && len(slots) == 0 {
		return nil
	}
	held := s.pointees(slots)
	if len(path) >= 2 && path[0] == '/' && path[1] == '*' && (len(path) == 2 || path[2] == '/') {
		path = path[2:]
	}
	var out []Loc
	for _, p := range ptrs {
		for _, l := range s.writeLocs(p) {
			out = append(out, Loc{l.Root, l.Path + path})
		}
	}
	for _, l := range held {
		out = append(out, Loc{l.Root, l.Path + path})
	}
	// the pointer is held in the cell: a function that is given the cell (a parameter) says the write below its "/*", and its caller
	// knows where the pointer in it points to (ptrAlias, mirror)
	for _, l := range slots {
		if !strings.HasSuffix(l.Path, "/[]") && !loaded {
			continue // a field: the cells below it are the object it holds, and every candidate of the call writes to its own (a field of a parameter: noteParamFieldWrite)
		}
		out = append(out, Loc{l.Root, l.Path + "/*" + path})
	}
	return out
}

// ifaceSlots are the cells that the interface value v was loaded out of: a variable through its address, a field, an element,
// or the step of a range.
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
		if isRangeValue(v) {
			return suffix(s.locs(in.Args[0]), "[]")
		}
	}
	return nil
}

// isRangeValue says whether v is the value that the step of a range gives: an element of what is ranged over, its first
// argument.
func isRangeValue(v *sg.Value) bool {
	in := v.Instr
	return len(in.Dsts) == 3 && in.Dsts[2] == v && in.Callee != nil && (in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS) && len(in.Args) >= 1
}
