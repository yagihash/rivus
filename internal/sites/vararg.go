package sites

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// The variadic arguments of a call are the last operand, a slice (model.SelVararg). A condition on one of them asks
// what was put at its place, when the slice is made at the call: the same shape that the flows of `varargN` read
// (taint.varargSlots).

// storeAt is where a value was put into a variadic slice: the instruction and the local that holds the value.
type storeAt struct {
	block, instr int
	value        ir.LocalID
}

// varargStores are the stores into each place of the slice that is operand k of the instruction at (block, instr), when
// that is known: the slice is made here on an array of its own, from its first element, only constant places of the
// array are written, and nothing but the call uses the slice. A call that is given no variadic argument has none.
func varargStores(form *irssa.Form, block, instr, k int) (map[int][]storeAt, bool) {
	f := form.Func
	ref := form.Operand(block, instr, k)
	for i := 0; i < 4; i++ {
		if ref.Kind == irssa.RefZero {
			return nil, true
		}
		if ref.Kind != irssa.RefInstr {
			break
		}
		in := f.Blocks[ref.Block].Instrs[ref.Index]
		if in.Op == ir.OpConst {
			return nil, true
		}
		if in.Op != ir.OpCopy || !in.View || in.Index != 1 || len(in.Args) != 1 || len(usesOfRef(form, ref)) != 1 {
			break
		}
		ref = form.Operand(ref.Block, ref.Index, 0)
		if ref.Kind == irssa.RefInstr && f.Blocks[ref.Block].Instrs[ref.Index].Op == ir.OpAlloc {
			return arrayStores(form, ref)
		}
	}
	return nil, false
}

// operandAt is an operand of an instruction, or of a terminator (instr is then the number of instructions of the block).
type operandAt struct{ block, instr, k int }

// usesOfRef are the operands that read the value r. A load or a store of a promoted variable is not a use of the value
// that it moves.
func usesOfRef(form *irssa.Form, r irssa.Ref) []operandAt {
	var out []operandAt
	for bi, b := range form.Func.Blocks {
		for ii, in := range b.Instrs {
			if form.IsPromotedAccess(in) {
				continue
			}
			for k := range in.Args {
				if form.Operand(bi, ii, k) == r {
					out = append(out, operandAt{bi, ii, k})
				}
			}
		}
		n := len(b.Term.Values)
		if b.Term.Kind == ir.TermBranch {
			n = 1
		}
		for k := range n {
			if form.Operand(bi, len(b.Instrs), k) == r {
				out = append(out, operandAt{bi, len(b.Instrs), k})
			}
		}
	}
	return out
}

// arrayStores are the stores into the array, when it is only written at constant places and sliced once.
func arrayStores(form *irssa.Form, array irssa.Ref) (map[int][]storeAt, bool) {
	stores := map[int][]storeAt{}
	views := 0
	for _, u := range usesOfRef(form, array) {
		instrs := form.Func.Blocks[u.block].Instrs
		if u.instr == len(instrs) {
			return nil, false
		}
		switch in := instrs[u.instr]; {
		case in.Op == ir.OpCopy && u.k == 0:
			views++
		case in.Op == ir.OpIndexStore && u.k == 0 && len(in.Args) >= 3 && form.Operand(u.block, u.instr, 2) != array:
			place, ok := constIndex(form, form.Operand(u.block, u.instr, 1))
			if !ok {
				return nil, false
			}
			stores[place] = append(stores[place], storeAt{u.block, u.instr, in.Args[2]})
		default:
			return nil, false
		}
	}
	return stores, views == 1
}

func constIndex(form *irssa.Form, r irssa.Ref) (int, bool) {
	switch r.Kind {
	case irssa.RefZero:
		return 0, true
	case irssa.RefInstr:
	default:
		return 0, false
	}
	in := form.Func.Blocks[r.Block].Instrs[r.Index]
	if in.Op != ir.OpConst {
		return 0, false
	}
	if in.Const == nil {
		return 0, true
	}
	if in.Const.Kind != ir.ConstInt {
		return 0, false
	}
	k, err := strconv.Atoi(in.Const.Value)
	return k, err == nil
}

// varargType says whether the variadic argument that c names, of the call at `at`, may be a value that c names. Where
// the arguments cannot be told apart, the type of the elements of the slice answers: it may be one when a value of that
// type can carry one.
func (e *entryEnv) varargType(fn *ir.Func, at *IRRef, in ir.Instr, c *model.ArgTypeCond, canon ir.TypeCanon) argType {
	args := fn.Blocks[at.Block].Instrs[at.Instr].Args
	if len(in.Args) == 0 || len(args) == 0 {
		return argOther
	}
	last := len(args) - 1
	// the call of a function that is given (givenSinks): its last operand may not be the slice of the instruction
	if in.Args[len(in.Args)-1] != args[last] {
		return argUndecided
	}
	form := e.formOf(fn)
	if form == nil {
		return argUndecided
	}
	stores, ok := varargStores(form, at.Block, at.Instr, last)
	if !ok {
		elem, isSlice := strings.CutPrefix(string(fn.Locals[args[last]].Type), "[]")
		switch {
		case !isSlice:
			return argUndecided
		case c.HoldsWith(elem, canon):
			return argHolds
		case e.mayCarry(c, elem, canon):
			return argUndecided
		}
		return argOther
	}
	out := argOther
	for _, s := range stores[c.Arg] {
		switch e.argType(fn, &IRRef{Func: at.Func, Block: s.block, Instr: s.instr}, s.value, c, canon) {
		case argHolds:
			return argHolds
		case argUndecided:
			out = argUndecided
		}
	}
	return out
}

// VarargPlaces are the places of the variadic slice, operand k of the instruction at (block, instr), that a value is put
// into, and whether they are known. The conditions on a variadic argument read them here and the flows of `varargN` in
// taint.varargSlots; a test of taint holds the two to the same answers.
func VarargPlaces(fn *ir.Func, block, instr, k int) ([]int, bool) {
	form, _ := irssa.Build(fn)
	if form == nil {
		return nil, false
	}
	stores, ok := varargStores(form, block, instr, k)
	if !ok {
		return nil, false
	}
	return slices.Sorted(maps.Keys(stores)), true
}
