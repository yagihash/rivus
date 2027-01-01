package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A deferred call (Go) reads a cell when the function is left, not where the `defer` statement is. The function is left at
// a return, and also wherever it panics or runtime.Goexit is called: the closure then reads what the cell holds at that
// time. So a write is seen by the call unless every way from it to an instruction that may leave the function goes through
// a strong store of the place (strong.go). What may leave is everything that staysInFunction does not name.

// cellRead is what a read sees of an element of a cell. The order is from what is the most certain: of several writers,
// the read is what the most certain of them gives (max).
type cellRead uint8

const (
	// readNever: the read does not see the element
	readNever cellRead = iota
	// readIfPanics: a deferred call sees it only where an instruction before the overwrite panics or ends the goroutine
	// (possible_panic)
	readIfPanics
	// readSeen: the read sees it on a way that needs no such thing
	readSeen
)

// possiblePanicDetail is the detail of the note of readIfPanics.
const possiblePanicDetail = "the variable is overwritten before every return, but a call or an instruction before that may panic or end the goroutine, " +
	"and the deferred function then reads the old value; where none of them can, this flow does not happen"

// seenWhenLeft is what the deferred call d sees of what w wrote at path of the cell.
func (s *state) seenWhenLeft(c *cellWrites, path string, w, d *sg.Instr) cellRead {
	switch {
	case s.canRunBefore(d, w):
		// written while the call is waiting: w itself may leave the function after it wrote (a call that panics)
		return s.leftBeforeOverwritten(c, path, w, w.Index)
	case !s.canRunBefore(w, d) || s.overwritten(c, path, w, d):
		return readNever
	}
	return s.leftBeforeOverwritten(c, path, d, d.Index+1)
}

// leftBeforeOverwritten is whether, and how, control can go from the instruction at index i of the block of `at` out of the
// function without a strong store of the place in between.
func (s *state) leftBeforeOverwritten(c *cellWrites, path string, at *sg.Instr, i int) cellRead {
	o := s.order
	key := killKey{w: at, path: path, cell: c} // no read: the keys of overwritten all have one
	if v, ok := o.left[key]; ok {
		return v
	}
	stores := c.strongStores(path, at)
	v := readNever
	switch {
	case !flowReaches(at.Block, i, stores, func(in *sg.Instr) bool { return !staysInFunction(in) }):
	case flowReaches(at.Block, i, stores, leavesForCertain) ||
		!flowReaches(at.Block, i, nil, func(in *sg.Instr) bool { return slices.Contains(stores, in) }):
		v = readSeen // where no overwrite comes after, there is nothing that a panic would come before
	default:
		v = readIfPanics
	}
	if o.left == nil {
		o.left = map[killKey]cellRead{}
	}
	o.left[key] = v
	return v
}

// leavesForCertain reports whether the instruction is a way out of the function that the code says: a return or a panic
// statement.
func leavesForCertain(in *sg.Instr) bool { return in.Op == sg.OpReturn || in.Op == sg.OpThrow }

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

// possiblePanic is the note of a value that the deferred call cc gets only where something panics (readIfPanics), at the
// `defer` statement.
func (s *state) possiblePanic(cc *callCtx, fn *sg.Func) *Uncertainty {
	return s.newNote(cc.in, KindPossiblePanic, possiblePanicDetail, s.eng.funcID(fn))
}
