package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function of the standard library calls code of the program on what it is given: fmt calls String, Error,
// Format and GoString on its operands, errors.Is calls Is and Unwrap, sort.Sort calls Len, Less and Swap. The
// extractor of Go says which methods (Callee.Implicit, the operand they are called on: Callee.ImplicitOperand;
// goir/stdcalls.go), and the call graph draws them as edges. The functions that call a function value they are
// given (sort.Search) are not here: the rows of calls of the model say it (callrows.go), from the same table.
//
// Here each such method is applied as a call at the site: the operand is its receiver, and what it takes besides is
// not known (nothing). What it returns is not used (as the interpolation of Dart: the value of a call that the
// source does not write does not reach the result). When the extractor could not tell the type of an operand (or a
// value inside what is printed may be printed through its own methods), the call says so, as a dynamic_dispatch.

// applyImplicit applies the methods that the call makes in the code of the standard library.
func (s *state) applyImplicit(cc *callCtx) {
	c := cc.in.Callee
	if c == nil || (len(c.Implicit) == 0 && !c.ImplicitUnknown) || cc.recv != nil {
		return
	}
	if len(s.eng.callRowsOf(cc.sym)) > 0 {
		return // a function that has rows of calls: callrows.go applies the function values it is given
	}
	if c.ImplicitOperand < 0 || c.ImplicitOperand >= len(cc.args) || cc.args[c.ImplicitOperand] == nil {
		return
	}
	op := cc.args[c.ImplicitOperand]
	ops := s.variadicElems(op) // the operands of fmt: what was stored in the slice of the variadic parameter
	if len(ops) == 0 {
		ops = []*sg.Value{op}
	}
	if c.ImplicitUnknown {
		s.newNote(cc.in, KindDynamicDispatch, cc.sym+" calls methods of its operand that rivus cannot tell: the type of the operand is not known, or a value inside it may be printed through its own methods", cc.sym)
	}
	// What the method throws is the panic of the call, unless the library recovers it (fmt does; sort and errors do not).
	// The Go extractor draws no exception edge today (HasExceptions is false for Go), so this has no effect on Go yet:
	// it is what the throw does once a Go panic reaches a handler.
	recovers := ir.StdCallRecoversPanic(cc.sym)
	var ids []string
	for _, id := range c.Implicit {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		fn := s.eng.prog.ByID[id]
		if fn == nil || len(fn.Params) == 0 {
			continue
		}
		for _, o := range ops {
			args := make([]*sg.Value, len(fn.Params))
			args[0] = o
			for k := 1; k < len(args); k++ {
				args[k] = &sg.Value{Kind: sg.KUndef} // what the library hands the method is not known
			}
			x := &callCtx{in: cc.in, args: args, roots: cc.roots, sym: cc.sym, rd: &redirect{}, made: true, throwsUp: !recovers}
			s.applySummary(x, fn, nil, nil, nil)
		}
	}
}

// implicitFuncs are the functions that applyImplicit applies at the call, so that the function that has the call is
// analysed after them (and again when their summaries change).
func (e *Engine) implicitFuncs(ci *sg.Instr) []*sg.Func {
	if ci.Op != ir.OpCall || ci.Callee == nil || len(ci.Callee.Implicit) == 0 || len(e.callRowsOf(ci.Callee.Symbol)) > 0 {
		return nil
	}
	var out []*sg.Func
	for _, id := range ci.Callee.Implicit {
		if f := e.prog.ByID[string(id)]; f != nil {
			out = append(out, f)
		}
	}
	return out
}
