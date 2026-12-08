package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// checkOnlyCallee reports whether the call is of a function of the project that only checks what it is given: it gives
// nothing back, writes nothing, throws nothing that is not a constant, and every call it makes is such a check or a
// function that gives only a number or a bool (unicode.IsLetter) and has nothing to write into. A character that is
// passed to it cannot get out through it, so passesCharOn does not count the call as one that takes it out. A form that is
// not plainly so (a store, a closure, a dynamic call, a result that is not a number, a function of the project that is
// not such a check, or one that is too deep) counts as taking it out: that is the side that never loses a flow.
func checkOnlyCallee(in *sg.Instr) bool {
	return in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Static != nil && checkOnlyFunc(in.Static, 0, map[*sg.Func]bool{})
}

const maxCheckOnlyDepth = 3

func checkOnlyFunc(fn *sg.Func, depth int, onPath map[*sg.Func]bool) bool {
	if fn == nil || fn.Dep || len(fn.Blocks) == 0 || depth > maxCheckOnlyDepth || onPath[fn] || len(fn.FreeVars) != 0 {
		return false
	}
	onPath[fn] = true
	defer delete(onPath, fn)
	for _, p := range fn.Params {
		switch p.Class {
		case ir.ClassNumber, ir.ClassBool, ir.ClassString:
		default:
			return false
		}
	}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpConst, ir.OpParam, ir.OpCopy, ir.OpUnop, ir.OpBinop, ir.OpConvert, sg.OpPhi, sg.OpJump, sg.OpBranch, sg.OpUnreachable:
			case sg.OpReturn:
				if len(in.Args) != 0 {
					return false
				}
			case sg.OpThrow:
				for _, a := range in.Args {
					if !constDerived(a, 0) {
						return false
					}
				}
			case ir.OpCall:
				if !checkOnlyCall(in, depth, onPath) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

func checkOnlyCall(in *sg.Instr, depth int, onPath map[*sg.Func]bool) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	if in.Callee.Symbol == "rt.rundefers" {
		return true // runs the deferred calls of the function, each of which is a call that is checked where it is made
	}
	if name := builtinName(in); name != "" {
		if name == "ssa:deferstack" {
			return true
		}
		if name != "panic" {
			return false
		}
		for _, a := range in.Args {
			if !constDerived(a, 0) {
				return false
			}
		}
		return true
	}
	if in.Static != nil && !in.Static.Dep && len(in.Static.Blocks) > 0 {
		return len(in.Dsts) == 0 && checkOnlyFunc(in.Static, depth+1, onPath)
	}
	// a function with no body: it must give a number or a bool, and have nothing to write into
	if len(in.Dsts) == 0 {
		return false
	}
	for _, a := range in.Args {
		if a != nil && a.Class != ir.ClassNumber && a.Class != ir.ClassBool && a.Class != ir.ClassString {
			return false
		}
	}
	for _, d := range in.Dsts {
		if d != nil && d.Class != ir.ClassNumber && d.Class != ir.ClassBool {
			return false
		}
	}
	return true
}

// constDerived reports whether the value is a constant, or made of constants by copies and conversions.
func constDerived(v *sg.Value, depth int) bool {
	if v == nil {
		return true
	}
	if v.Kind == sg.KConst {
		return true
	}
	if depth > 4 || v.Instr == nil {
		return false
	}
	switch v.Instr.Op {
	case ir.OpCopy, ir.OpConvert:
		for _, a := range v.Instr.Args {
			if !constDerived(a, depth+1) {
				return false
			}
		}
		return true
	}
	return false
}
