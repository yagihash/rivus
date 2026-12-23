package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function value that a package which is not read is given inside another value (a field of an options struct, an element of
// a slice) is not taken to be called as one given by itself is (replacedRows), and no row of calls names it: the call is told
// in a note, so that a flow through the function is not left out in silence. A struct that another function made and returned
// is not looked into (Go).

// replacedHeldFuncs notes a call of a function of a declared package that is given function values that neither a row of
// calls nor assumed_call calls.
func (s *state) replacedHeldFuncs(cc *callCtx) {
	ci := cc.in
	e := s.eng
	if s.inDep() {
		return
	}
	unit := e.replacedUnit(ci)
	if unit == "" {
		return
	}
	says := e.saysCalls(ci)
	if says && !e.rules.Calls[cc.sym] {
		return // the rows of the implementations say what is called
	}
	// named are the operands that a row of calls calls a function of
	named := map[string]bool{}
	if says {
		for _, p := range e.rules.Propagators[cc.sym] {
			for _, r := range p.Calls {
				at, _, _ := strings.Cut(r.Fn+r.On, ".")
				named[at] = true
			}
		}
	}
	held := func(at string, v *sg.Value) bool {
		if v == nil || named[at] || (!says && isFuncOperand(e, v)) {
			return false
		}
		if s.funcStores == nil {
			s.funcStores = s.storeWalk()
		}
		if says && isFuncOperand(e, v) && v.Kind != sg.KConst {
			return true
		}
		if s.funcStores.holdsFunc(e, v, map[*sg.Value]bool{}) {
			return true
		}
		// Dart: what a constructor put in an object is in the cells of the function values (funccells.go)
		if s.funcCellsOn() {
			for _, f := range s.flatten(s.locs(v)) {
				if isFuncElem(f.E) {
					return true
				}
			}
		}
		return false
	}
	found := held("recv", ci.Recv())
	for i, a := range ci.CallArgs() {
		found = found || held("arg"+itoa(i), a)
	}
	if found {
		s.newNote(ci, KindFuncValueIntoDependency, "func_value_into_dependency: a function is passed to "+cc.sym+
			", in a value or by itself, and no row of calls says that it is called: the body of the "+unit+
			" is not read, so a call of it inside is not followed. A `calls:` row for the function says what it calls back, and -rules-exclude of the pack or -read-declared-bodies reads the body", cc.sym)
	}
}

// storeWalk is what each storage of a function is written with.
type storeWalk struct{ into map[*sg.Value][]*sg.Value }

func (s *state) storeWalk() *storeWalk {
	w := &storeWalk{into: map[*sg.Value][]*sg.Value{}}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
				if len(in.Args) >= 2 {
					at := storageOf(in.Args[0])
					w.into[at] = append(w.into[at], in.Args[len(in.Args)-1])
				}
			}
		}
	}
	return w
}

// storageOf follows an address, or a view of storage, back to what it is a part of.
func storageOf(v *sg.Value) *sg.Value {
	for i := 0; i < 16 && v.Kind == sg.KResult && v.Instr != nil && len(v.Instr.Args) > 0; i++ {
		switch v.Instr.Op {
		case ir.OpAddrOf, ir.OpCopy, ir.OpConvert:
			v = v.Instr.Args[0]
		default:
			return v
		}
	}
	return v
}

// holdsFunc says whether a function value was put in v, or in a value that was put in it.
func (w *storeWalk) holdsFunc(e *Engine, v *sg.Value, seen map[*sg.Value]bool) bool {
	if v == nil || v.Kind == sg.KConst || seen[v] {
		return false
	}
	seen[v] = true
	if isFuncOperand(e, v) {
		return true
	}
	if v.Instr != nil && (v.Kind == sg.KPhi || v.Kind == sg.KResult) {
		in := v.Instr
		switch {
		case v.Kind == sg.KPhi, in.Op == ir.OpConvert, in.Op == ir.OpCopy, in.Op == ir.OpAddrOf,
			in.Op == ir.OpCall && builtinName(in) == "append":
			for _, a := range in.Args {
				if w.holdsFunc(e, a, seen) {
					return true
				}
			}
		case in.Op == ir.OpLoad && len(in.Args) > 0:
			if w.holdsFunc(e, storageOf(in.Args[0]), seen) {
				return true
			}
		}
	}
	for _, x := range w.into[v] {
		if w.holdsFunc(e, x, seen) {
			return true
		}
	}
	return false
}
