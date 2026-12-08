package goir

import (
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// The length of a slice value is fixed when the value is made: the slice header does not change. appendAt tells the analysis the
// length of the slice that an append adds to when it is known, so that the elements the append adds are at the places "[n]",
// "[n+1]" ... and not any element (ir.Instr.Index of the call is n+1, 0 when it is not known or beyond maxFixedElem). The length is
// known for a value that is
//
//   - a slice of an array that this function allocates, with a low and a high bound that are constants or missing (`[]T{a, b}`,
//     `s[1:3]` of such an array: the literal makes `Slice(alloc [2]T)`);
//   - `make([]T, n)` with a constant n;
//   - an append of a slice of a known length and a slice (the variadic one) of a known length;
//   - the value of a local variable that is declared with its first store, and whose stores all store a value of one known length (the
//     variable is not captured and its address is not taken: go/ssa without lifting keeps `s := f()` as a variable).
//
// Anything else (a parameter, a call, a φ, a store that is in a loop that feeds itself) is not known: the append puts its
// elements at any element, as before.

// sliceLen is the length of v when it is known.
func sliceLen(v ssa.Value, seen map[ssa.Value]bool) (int, bool) {
	if seen[v] {
		return 0, false
	}
	seen[v] = true
	defer delete(seen, v)
	switch v := v.(type) {
	case *ssa.Slice:
		a, ok := v.X.(*ssa.Alloc)
		if !ok {
			return 0, false
		}
		p, ok := a.Type().Underlying().(*types.Pointer)
		if !ok {
			return 0, false
		}
		arr, ok := p.Elem().Underlying().(*types.Array)
		if !ok {
			return 0, false
		}
		lo, hi := int64(0), arr.Len()
		if v.Low != nil {
			if lo, ok = constInt(v.Low); !ok {
				return 0, false
			}
		}
		if v.High != nil {
			if hi, ok = constInt(v.High); !ok {
				return 0, false
			}
		}
		if lo < 0 || hi < lo || hi > arr.Len() {
			return 0, false
		}
		return int(hi - lo), true
	case *ssa.MakeSlice:
		n, ok := constInt(v.Len)
		if !ok || n < 0 || n > maxFixedElem {
			return 0, false
		}
		return int(n), true
	case *ssa.Call:
		if b, _ := v.Call.Value.(*ssa.Builtin); b != nil && b.Name() == "append" && len(v.Call.Args) == 2 {
			x, ok := sliceLen(v.Call.Args[0], seen)
			if !ok {
				return 0, false
			}
			y, ok := sliceLen(v.Call.Args[1], seen)
			if !ok {
				return 0, false
			}
			return x + y, true
		}
	case *ssa.UnOp:
		if v.Op != token.MUL {
			return 0, false
		}
		return varLen(v.X, seen)
	}
	return 0, false
}

// varLen is the length that the local variable a always holds: every store into it stores a slice of the same known length, the
// variable is not captured, its address is used for nothing but loads and stores into it, and its first store comes right after it
// in its block, before any load: a read before a store would see the zero value, a nil slice.
func varLen(a ssa.Value, seen map[ssa.Value]bool) (int, bool) {
	al, ok := a.(*ssa.Alloc)
	if !ok || al.Heap {
		return 0, false
	}
	refs := al.Referrers()
	if refs == nil {
		return 0, false
	}
	n, have := 0, false
	for _, r := range *refs {
		switch r := r.(type) {
		case *ssa.Store:
			if r.Addr != ssa.Value(al) || r.Val == ssa.Value(al) {
				return 0, false
			}
			m, ok := sliceLen(r.Val, seen)
			if !ok || (have && m != n) {
				return 0, false
			}
			n, have = m, true
		case *ssa.UnOp:
			if r.Op != token.MUL {
				return 0, false
			}
		case *ssa.DebugRef:
		default:
			return 0, false
		}
	}
	if !have {
		return 0, false
	}
	// the first thing that the block does with the variable is a store
	for _, in := range al.Block().Instrs {
		switch in := in.(type) {
		case *ssa.Store:
			if in.Addr == ssa.Value(al) {
				return n, true
			}
		case *ssa.UnOp:
			if in.X == ssa.Value(al) {
				return 0, false
			}
		}
		if in == ssa.Instruction(al) {
			continue
		}
		if usesAlloc(in, al) {
			return 0, false
		}
	}
	return 0, false
}

func usesAlloc(in ssa.Instruction, al *ssa.Alloc) bool {
	for _, o := range in.Operands(nil) {
		if o != nil && *o == ssa.Value(al) {
			return true
		}
	}
	return false
}

func constInt(v ssa.Value) (int64, bool) {
	c, ok := v.(*ssa.Const)
	if !ok || c.Value == nil || c.Value.Kind() != constant.Int {
		return 0, false
	}
	k, exact := constant.Int64Val(c.Value)
	return k, exact
}

// appendAt is ir.Instr.Index of a call of append(x, y): the length of x plus 1 when it is known and below maxFixedElem, else 0.
func appendAt(x ssa.Value) int {
	n, ok := sliceLen(x, map[ssa.Value]bool{})
	if !ok || n >= maxFixedElem {
		return 0
	}
	return n + 1
}
