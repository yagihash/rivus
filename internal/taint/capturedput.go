package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure of Go or Dart that puts a captured pointer into an object that it is passed (`func(m *M) { m.o = o }`, a functional
// option). The summary says an alias only for a parameter that is stored as it is (paramStoreAliases), so whoever calls the
// closure does not know that the object holds what was captured, and a write through the field is lost.
//
// The note is at the store, not at the writes: there is one for each such statement however many callers write through the
// object, and the writes could be told only if the summaries of every function that hands the object on carried it.

const capturedPutDetail = "a closure puts a pointer that it captured into what it is passed (as an option function does), and the callers are not told what is held there: a write made through it later is not followed to the captured object, so a read of that object may not have what was written (rivus' limit, not the code's)"

// capturedPutNotes notes each store of a closure that puts what may hold a pointer, taken from a captured variable, into a
// parameter: a field, an element, or what the parameter points to. Whether something is written later is not known here.
func (s *state) capturedPutNotes() {
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangRust || s.inDep() || len(s.fn.FreeVars) == 0 {
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
			default:
				continue
			}
			v := storedValue(in)
			if !s.carriesPointer(v) || !s.isCaptured(v, map[*sg.Value]bool{}) {
				continue
			}
			if slices.ContainsFunc(s.slotsOf(in), func(l Loc) bool { return s.rootKind(l.Root) == sg.KParam }) {
				s.newNote(in, KindUnsupported, capturedPutDetail, "")
			}
		}
	}
}

// carriesPointer says whether something may be written through v: a pointer, a slice or a map, an interface value, or a
// struct that may hold one of them.
func (s *state) carriesPointer(v *sg.Value) bool {
	return v != nil && v.Kind != sg.KConst && s.classCarriesPointer(v.Class, v.Type)
}

// classCarriesPointer is carriesPointer for a value of the class c and the type t.
func (s *state) classCarriesPointer(c ir.TypeClass, t ir.TypeID) bool {
	return sg.PointerLike(c) || c == ir.ClassInterface || c == ir.ClassStruct && (t == "" || s.typeMayHoldPointer(t))
}

// elemsCarryPointer is carriesPointer for the elements of a slice of the type t. A predeclared type that is copied
// carries none, whether or not the program has a value of it (a program may only pass a []byte around); any other element
// type that no value of the program has is taken to carry one.
func (s *state) elemsCarryPointer(t ir.TypeID) bool {
	elem := containerElem(t)
	if isPredeclaredCopy(elem) {
		return false
	}
	c, known := s.eng.classOfType(elem)
	return !known || s.classCarriesPointer(c, elem)
}

// isPredeclaredCopy says whether t is a predeclared type of Go whose values hold no pointer: a number, a bool or a string.
func isPredeclaredCopy(t ir.TypeID) bool {
	if _, isInt := intWidth(t); isInt {
		return true
	}
	switch t {
	case "float32", "float64", "complex64", "complex128", "bool", "string":
		return true
	}
	return false
}

// isCaptured says whether v was taken from a variable that the closure captured: what it points to is reached from one, or
// (a struct or an interface value, which points nowhere itself) it was read out of one. A value made of others is followed
// back to them; seen stops the walk where a φ goes round a loop.
func (s *state) isCaptured(v *sg.Value, seen map[*sg.Value]bool) bool {
	if v == nil || v.Kind == sg.KConst || seen[v] {
		return false
	}
	seen[v] = true
	if in := v.Instr; in != nil && (v.Kind == sg.KResult || v.Kind == sg.KPhi) {
		var from []*sg.Value
		switch in.Op {
		case ir.OpTypeAssert, sg.OpPhi, ir.OpCopy:
			from = in.Args
		case ir.OpConvert:
			// ([]byte(s) and a string put into an interface are copies, which nothing writes through to the original)
			if len(in.Args) == 1 && s.carriesPointer(in.Args[0]) {
				from = in.Args
			}
		case ir.OpCall:
			// append puts what the elements of the second slice hold into the result
			if builtinName(in) == "append" && len(in.CallArgs()) > 1 {
				if more := in.CallArgs()[1]; pointerLike(more) && s.elemsCarryPointer(more.Type) {
					from = []*sg.Value{more}
				}
			}
		}
		if slices.ContainsFunc(from, func(a *sg.Value) bool { return s.isCaptured(a, seen) }) {
			return true
		}
	}
	at := append(s.locs(v), s.heldByIface(v)...)
	if in := v.Instr; v.Kind == sg.KResult && in != nil && (in.Op == ir.OpLoad || in.Op == ir.OpFieldLoad || in.Op == ir.OpIndexLoad) {
		at = append(at, s.loadSources(in)...)
	}
	at = append(at, s.elemPointees(suffix(s.locs(v), "[]"))...)
	return slices.ContainsFunc(at, func(l Loc) bool { return s.rootKind(l.Root) == sg.KFreeVar })
}

// rootKind is the kind of the parameter or the free variable that r is, and 0 for another root.
func (s *state) rootKind(r Root) sg.ValueKind {
	if _, ok := s.paramRoot[r]; !ok || r.V == nil {
		return 0
	}
	return r.V.Kind
}
