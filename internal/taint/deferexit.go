package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A deferred call (Go) reads a cell when the function is left, not where the `defer` statement is. The function is left at
// a return, and also wherever it panics or runtime.Goexit is called: the closure then reads what the cell holds at that
// time. So a write is seen by the call unless every way from it to an instruction that may leave the function goes through
// a strong store of the place (strong.go). What may leave is everything that staysInFunction does not name.

// seenWhenLeft reports whether the deferred call d can see what w wrote at path of the cell.
func (s *state) seenWhenLeft(c *cellWrites, path string, w, d *sg.Instr) bool {
	switch {
	case s.canRunBefore(d, w):
		// written while the call is waiting: w itself may leave the function after it wrote (a call that panics)
		return s.leftBeforeOverwritten(c, path, w, w.Index)
	case !s.canRunBefore(w, d) || s.overwritten(c, path, w, d):
		return false
	}
	return s.leftBeforeOverwritten(c, path, d, d.Index+1)
}

// leftBeforeOverwritten reports whether control can go from the instruction at index i of the block of `at` to one that may
// leave the function, without a strong store of the place in between.
func (s *state) leftBeforeOverwritten(c *cellWrites, path string, at *sg.Instr, i int) bool {
	o := s.order
	key := killKey{w: at, path: path, cell: c} // no read: the keys of overwritten all have one
	if v, ok := o.kills[key]; ok {
		return v
	}
	v := flowReaches(at.Block, i, c.strongStores(path, at), func(in *sg.Instr) bool { return !staysInFunction(in) })
	if o.kills == nil {
		o.kills = map[killKey]bool{}
	}
	o.kills[key] = v
	return v
}

// staysInFunction reports whether control certainly goes on to the next instruction of the function: the instruction
// cannot panic, end the goroutine or return. Only what is named here is certain (no call but a `defer` statement, no
// index, no access through an address that may be nil).
func staysInFunction(in *sg.Instr) bool {
	switch in.Op {
	case sg.OpPhi, sg.OpJump, sg.OpBranch, ir.OpConst, ir.OpParam, ir.OpMakeClosure, ir.OpGlobalLoad, ir.OpGlobalStore:
		return true
	case ir.OpCopy:
		return in.IR != nil && !in.IR.View // a slice expression checks its bounds
	case ir.OpUnop:
		return in.IR != nil && (in.IR.Operator == "-" || in.IR.Operator == "!" || in.IR.Operator == "^")
	case ir.OpBinop:
		// division and shifts panic on some operands, and so does the comparison of two interfaces
		if in.IR == nil {
			return false
		}
		switch in.IR.Operator {
		case "+", "-", "*", "&", "|", "^", "&^", "<", "<=", ">", ">=":
			return true
		}
		return false
	case ir.OpConvert:
		return in.IR != nil && (in.IR.Operator == "make_interface" || in.IR.Operator == "change_interface")
	case ir.OpLoad, ir.OpStore, ir.OpFieldLoad, ir.OpFieldStore:
		return len(in.Args) > 0 && isVariable(in.Args[0])
	case ir.OpAddrOf:
		return in.IR != nil && (in.IR.Global != "" || (len(in.Args) == 1 && isVariable(in.Args[0])))
	case ir.OpCall:
		// a `defer` statement only registers the call. One of a method through an interface evaluates the method, which panics
		// for a nil interface.
		return isDeferred(in) && in.Callee != nil && in.Callee.Kind != ir.CalleeDynamic
	}
	return false
}

// isVariable reports whether the value is the address of a variable the function makes, which is never nil.
func isVariable(v *sg.Value) bool {
	v = madeBy(v)
	return v.Instr != nil && v.Instr.Op == ir.OpAlloc
}
