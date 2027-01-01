package taint

import (
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// builtTypes tells the type that a value was made with, where the code says it: the only question a call through an
// interface is narrowed by. What it cannot tell is empty, which keeps every implementation.
type builtTypes struct {
	results sync.Map // *sg.Func -> string: the type of what a Dart function returns (result)
}

// of is the type of the value v when v was made as that type and no other: a value made by make_interface has the
// dynamic type of its operand, an object that a constructor of Dart makes has the class of the constructor
// (ir.Callee.Makes), and so has what a Dart function returns when every return of it gives that one type.
func (m *builtTypes) of(v *sg.Value) string { return m.value(v, nil) }

// value is of; seen are the functions that the walk is inside of.
func (m *builtTypes) value(v *sg.Value, seen map[*sg.Func]bool) string {
	if v == nil || v.Kind != sg.KResult || v.Instr == nil {
		return ""
	}
	in := v.Instr
	switch in.Op {
	case ir.OpAlloc:
		// an object made right there (a closure of Rust, passed on to a generic function) has the type it was made with.
		// Not in Dart: the alloc of a constructor is the object of the subclass whose constructor calls it, too
		// (`this` in `Base() { put(this) }`).
		if v.Func != nil && ir.LangOf(ir.FuncID(v.Func.ID)) == ir.LangDart {
			return ""
		}
		return string(v.Type)
	case ir.OpCopy:
		if len(in.Args) == 1 {
			return m.value(in.Args[0], seen)
		}
	case ir.OpCall:
		switch {
		case v.Index != 0 || in.Callee == nil:
		case in.Callee.Makes != "":
			return string(in.Callee.Makes)
		case in.Static != nil:
			return m.result(in.Static, seen)
		}
	case ir.OpConvert:
		if len(in.Args) != 1 || in.Args[0] == nil {
			return ""
		}
		if strings.Contains(string(v.Type), "dyn ") {
			// a conversion to a trait object of Rust (`&mut b` as `&mut dyn Write`): what it was made of, which
			// the receivers of a method row are read by too
			return receiverType(in.Args[0])
		}
		if in.IR != nil && in.IR.Operator == "make_interface" {
			return string(in.Args[0].Type)
		}
	}
	return ""
}

// result is the one type that every return of fn gives, for a function of Dart that no subclass can override (it
// has no receiver) and whose body is read. It is empty when a return gives a value whose type is not known, or two
// returns differ. What an async function returns is what awaiting its call gives.
func (m *builtTypes) result(fn *sg.Func, seen map[*sg.Func]bool) string {
	if fn.Recv || ir.LangOf(ir.FuncID(fn.ID)) != ir.LangDart {
		return ""
	}
	if t, ok := m.results.Load(fn); ok {
		return t.(string)
	}
	// a function that returns what a call of itself returns: no type, whichever function the walk began at
	if seen[fn] {
		return ""
	}
	if seen == nil {
		seen = map[*sg.Func]bool{}
	}
	seen[fn] = true
	defer delete(seen, fn)
	out := m.returned(fn, seen)
	m.results.Store(fn, out)
	return out
}

// returned is the one type of the values that the returns of fn give, or empty.
func (m *builtTypes) returned(fn *sg.Func, seen map[*sg.Func]bool) string {
	out := ""
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			if len(in.Args) != 1 {
				return ""
			}
			t := m.value(in.Args[0], seen)
			if t == "" || out != "" && t != out {
				return ""
			}
			out = t
		}
	}
	return out
}

// reachable leaves out of the candidates fns of a call of Dart through an interface the ones that a receiver of
// the type c cannot reach, as a guard of the same call is left out for an argument of that type (excludes).
func (m *builtTypes) reachable(c string, fns []*sg.Func, inherit map[ir.TypeID]ir.FuncID) []*sg.Func {
	specs := receiverSpecs(fns, true, inherit)
	if c == "" || specs == nil {
		return fns
	}
	var out []*sg.Func
	for i, fn := range fns {
		if !specs[i].excludes(c) {
			out = append(out, fn)
		}
	}
	return out
}

// builtTypes is the types of the values that are made in the program.
func (e *Engine) builtTypes() *builtTypes {
	e.builtOnce.Do(func() { e.built = &builtTypes{} })
	return e.built
}
