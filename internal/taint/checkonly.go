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
	// a function with no body, or a dependency (its body is read only for writes): it must give a number or a bool, and have
	// nothing to write into
	if len(in.Dsts) == 0 {
		return false
	}
	if in.Static != nil && in.Static.Dep && len(in.Static.Blocks) > 0 && !depWritesNothing(in.Static, 0, map[*sg.Func]bool{}) {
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

// writingBuiltins are the builtins that write into what they are given or what they close.
var writingBuiltins = map[string]bool{"copy": true, "append": true, "delete": true, "clear": true, "close": true}

// mayWrite reports whether an instruction of this op can write something that outlives it, by its kind alone. An op that rivus
// does not model (OpUnsupported) counts as one that writes. A call is not decided here: it has a callee to look at.
func mayWrite(op ir.Op) bool {
	switch op {
	case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore, ir.OpGlobalStore, ir.OpMakeClosure, ir.OpUnsupported:
		return true
	}
	return false
}

// depWritesNothing reports whether the body of a dependency's function writes nothing that outlives the call: no store to a
// field, an element, a global or through a pointer, no closure or unsupported instruction, no builtin that writes, and every call in it is of a function that writes nothing
// either (a static call, to a body that is read in the same way, or to none) or a builtin. Its signature alone (numbers in,
// a number out) does not say so: a dependency can take a number and set a global. A call that is not static, or a body that
// is deeper than maxCheckOnlyDepth, counts as writing.
func depWritesNothing(fn *sg.Func, depth int, onPath map[*sg.Func]bool) bool {
	if depth > maxCheckOnlyDepth || onPath[fn] {
		return false
	}
	onPath[fn] = true
	defer delete(onPath, fn)
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if mayWrite(in.Op) {
				return false
			}
			switch in.Op {
			case ir.OpCall:
				if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
					return false
				}
				if name := builtinName(in); name != "" {
					if writingBuiltins[name] {
						return false
					}
					continue
				}
				if in.Callee.Symbol == "rt.rundefers" {
					continue
				}
				if in.Static != nil && len(in.Static.Blocks) > 0 {
					if !depWritesNothing(in.Static, depth+1, onPath) {
						return false
					}
					continue
				}
				// no body to read: it can write only through what it is given, so an argument that is not a number, a bool or a
				// string (a pointer, a slice, a map) is a place it may write into
				for _, a := range in.Args {
					if a != nil && a.Class != ir.ClassNumber && a.Class != ir.ClassBool && a.Class != ir.ClassString {
						return false
					}
				}
			}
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
