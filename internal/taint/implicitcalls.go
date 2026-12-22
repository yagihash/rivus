package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A function of the standard library calls code of the program on what it is given: fmt calls String, Error,
// Format and GoString on its operands, errors.Is calls Is and Unwrap, sort.Sort calls Len, Less and Swap. The
// extractor of Go says which methods (Callee.Implicit, the operand they are called on: Callee.ImplicitOperand;
// goir/stdcalls.go), and the call graph draws them as edges. The functions that call a function value they are
// given (sort.Search) are not here: the rows of calls of the model say it (callrows.go), from the same table.
//
// Here each such method is applied as a call at the site: the operand is its receiver, and what it takes besides is
// not known (nothing). What it returns goes where the library puts what it prints (implicitRetDest): the result of
// fmt.Sprint*, Errorf and Append*, the content of the writer of fmt.Fprint*, the result of errors.Unwrap. The others do
// not put it into their result (errors.Is and As answer a bool or fill a pointer, sort.* answers nothing of it; Print*
// writes to stdout), so what the method returns is dropped there. When the extractor could not tell the type of an operand (or a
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
	rd := &redirect{ret: s.implicitRet(cc)}
	var ids []string
	for _, id := range c.Implicit {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		fn := s.eng.prog.ByID[id]
		if !hasReadBody(fn) {
			continue
		}
		for _, o := range ops {
			args := make([]*sg.Value, len(fn.Params))
			args[0] = o
			for k := 1; k < len(args); k++ {
				args[k] = &sg.Value{Kind: sg.KUndef} // what the library hands the method is not known
			}
			x := &callCtx{in: cc.in, args: args, roots: cc.roots, sym: cc.sym, rd: rd, made: true, throwsUp: !recovers}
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

// implicitRetDest says where what the methods return goes, for the functions of the table whose result holds it. The
// place is a selector of the model (the same as the `flows` of the function says for its arguments).
var implicitRetDest = map[string]string{
	"fmt.Sprint": "result", "fmt.Sprintln": "result", "fmt.Sprintf": "result", "fmt.Errorf": "result",
	"fmt.Append": "result", "fmt.Appendln": "result", "fmt.Appendf": "result",
	"fmt.Fprint": "arg0.content", "fmt.Fprintln": "arg0.content", "fmt.Fprintf": "arg0.content",
	"errors.Unwrap": "result",
}

// implicitRet are the places that what the methods return goes to at the call (none for a function that is not in
// implicitRetDest).
func (s *state) implicitRet(cc *callCtx) []Loc {
	t, ok := implicitRetDest[cc.sym]
	if !ok {
		return nil
	}
	to, err := model.ParseDest(t)
	if err != nil || to.Part != "" { // a part of a position is not where a return value goes (callRowDests)
		return nil
	}
	if to.Kind == model.SelResult {
		if to.Index < len(cc.roots) {
			return suffixField([]Loc{{cc.roots[to.Index], ""}}, to.Field)
		}
		return nil
	}
	if to.Index >= len(cc.args) || cc.args[to.Index] == nil {
		return nil
	}
	v := cc.args[to.Index]
	here := append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...)
	if to.Content && s.contentOnly(to, v, false) {
		for i := range here {
			here[i].Path = pathJoin(here[i].Path, model.ContentStep)
		}
	}
	return here
}

// hasReadBody says that the method an implicit call reaches has a body that is read (a type of a dependency has none).
// applyImplicit and implicitStandsForUnmodeled both decide by it: if they differed, the flat carry would be left out for
// a method that carries nothing, and the value would be lost.
func hasReadBody(fn *sg.Func) bool { return fn != nil && len(fn.Params) != 0 }

// implicitStandsForUnmodeled says that the methods the call reaches (applyImplicit) are all that the call does with its
// operand, so the flat carry of an unmodelled call is left out. errors.Unwrap returns what the Unwrap method of its
// operand returns, nothing of the operand itself: with the method known, the flat carry would put the operand into a cell
// of the result beside the cell that the method's return fills (a path through it takes the place of the method's, and
// says unmodeled_library_call), and would give a value to the result of a known Unwrap that returns nil or a field that holds nothing tainted. When no method is known
// (an error of a library whose body is not read, such as the one of fmt.Errorf), the carry stays. The same when any one
// of the methods has no body that is read (a type of a dependency): applyImplicit carries nothing for it, and the carry
// is all that is left of the value.
func (s *state) implicitStandsForUnmodeled(cc *callCtx) bool {
	c := cc.in.Callee
	if !implicitOnlyCall[cc.sym] || c == nil || len(c.Implicit) == 0 || cc.recv != nil || len(s.eng.callRowsOf(cc.sym)) != 0 {
		return false
	}
	for _, id := range c.Implicit {
		if !hasReadBody(s.eng.prog.ByID[string(id)]) {
			return false
		}
	}
	return true
}

// implicitOnlyCall are the functions whose result is what the method of the operand returns and nothing of the operand
// itself (implicitStandsForUnmodeled).
var implicitOnlyCall = map[string]bool{"errors.Unwrap": true}
