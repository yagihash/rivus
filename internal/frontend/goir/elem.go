package goir

import (
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// maxFixedElem bounds the elements that get a cell of their own: an index below it that is a constant, in an array that is
// not longer than it (a literal of many elements is one cell, as it was), is told to the analysis (ir.Instr.Index of an
// index_load and an index_store); one that is not, or is beyond it, is any element. A fixed number, so that the result
// does not depend on the order of the work.
const maxFixedElem = 8

// fixedElem is k+1 for an access to the element k of an array or a slice when the index is a constant below
// maxFixedElem, and 0 for any other (a map, a string, an index that is not a constant).
func fixedElem(x, idx ssa.Value) int {
	if !isPositional(x.Type()) || arrayLen(x.Type()) > maxFixedElem {
		return 0
	}
	c, ok := idx.(*ssa.Const)
	if !ok || c.Value == nil || c.Value.Kind() != constant.Int {
		return 0
	}
	k, exact := constant.Int64Val(c.Value)
	if !exact || k < 0 || k >= maxFixedElem {
		return 0
	}
	return int(k) + 1
}

// addrElem is fixedElem for the address of an element (an IndexAddr that is not fused into a load or a store), 0 where the
// element is a pointer or a container: those are any element ("[]/*", internal/taint/elemidx.go), as for a load.
func addrElem(in *ssa.IndexAddr) int {
	if p, ok := in.Type().Underlying().(*types.Pointer); ok {
		if c := classOf(p.Elem()); c == ir.ClassPointer || c == ir.ClassContainer {
			return 0
		}
	}
	return fixedElem(in.X, in.Index)
}

// isPositional reports whether the type is an array, a pointer to an array or a slice: what an index counts the
// elements of.
func isPositional(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Array, *types.Slice:
		return true
	case *types.Pointer:
		_, ok := u.Elem().Underlying().(*types.Array)
		return ok
	}
	return false
}

// fromFirst is k+1 for a slice expression that starts at the element k of what it slices (no low bound is 0) when the low
// bound is a constant below maxFixedElem: then the element j of the result is the element k+j of the operand. 1 says that
// it starts at the first element (the same cells, the places kept). Any other low bound (0) moves them by an amount that is not known.
func fromFirst(in *ssa.Slice) int {
	if in.Low == nil {
		return 1
	}
	if c, ok := in.Low.(*ssa.Const); ok && c.Value != nil && c.Value.Kind() == constant.Int {
		if k, exact := constant.Int64Val(c.Value); exact && k >= 0 && k < maxFixedElem {
			return int(k) + 1
		}
	}
	return 0
}

// arrayLen is the length of an array, or of the array a pointer points to; 0 for a slice.
func arrayLen(t types.Type) int64 {
	u := t.Underlying()
	if p, ok := u.(*types.Pointer); ok {
		u = p.Elem().Underlying()
	}
	if a, ok := u.(*types.Array); ok {
		return a.Len()
	}
	return 0
}
