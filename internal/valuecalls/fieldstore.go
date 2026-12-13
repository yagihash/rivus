package valuecalls

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// A function value that is read from a field or an element of an object that the function makes and keeps to itself (a
// struct that holds function pointers, an array of them, the tuple of the arguments of a closure call: Rust) is one of
// the functions that the function writes there. The extractor of Rust gives no call graph for such a call, and the
// functions flow through memory, which funcsOf does not follow, so without this the call has no candidate and the
// analysis takes it for a call of any function.
//
// It is the union of the writes of that field (or of that element, when the index is a constant) anywhere in the function,
// not the one write that reaches the read: the field is not told apart by where it was written. It gives up (the read is
// not traced: the call has the functions found elsewhere, and is said not to have all of them) at the first thing it cannot
// follow: the address of the object going anywhere but to a read or a write of one of its fields or elements (a call, a
// closure, a return, a φ, a store of the whole object, the object being the value that is written), an element read by an
// index that is not a constant, and an object that is not an alloc of the function (a parameter, the result of a call, a
// load from memory).

// isDartFunc says whether the ID is of a Dart function. The functions that a Dart object holds are found in the cells of the
// analysis (taint, funccells.go), which a call that has candidates does not use: Dart is left to them.
func isDartFunc(id ir.FuncID) bool {
	s := string(id)
	return strings.HasPrefix(s, "package:") || strings.HasPrefix(s, "file:") || strings.HasPrefix(s, "dart:")
}

// fieldRead is the object and the place a field_load or an index_load reads, when it is one this walk can follow.
type fieldRead struct {
	obj   irssa.Ref
	field string
	elem  int // the index of a constant element (ir.Instr.Index), 0 for a field
	// iter is set when what is read is the item that a `for` loop over an array gives: obj is the result of the call of
	// Iterator::next, and the read is of any element of the array that the iterator was made from (anyElem)
	iter bool
}

const (
	intoIterSymbol = "std::iter::IntoIterator::into_iter"
	nextSymbol     = "std::iter::Iterator::next"
	someField      = "Some.0"
)

// fieldReadOf says what the instruction at ref reads, when it is a field or an element of a variable of the function.
func (r *resolver) fieldReadOf(f *ir.Func, form *irssa.Form, ref irssa.Ref) (fieldRead, bool) {
	if ref.Kind != irssa.RefInstr || isDartFunc(f.ID) {
		return fieldRead{}, false
	}
	in := &f.Blocks[ref.Block].Instrs[ref.Index]
	switch {
	case in.Op == ir.OpFieldLoad && len(in.Args) == 1 && in.Field == someField && !form.IsPromotedAccess(*in):
		call, ok := r.callOf(f, form, form.Operand(ref.Block, ref.Index, 0), nextSymbol)
		if !ok {
			return fieldRead{}, false
		}
		return fieldRead{obj: call, field: someField, iter: true}, true
	case in.Op == ir.OpFieldLoad && len(in.Args) == 1 && in.Field != "" && !form.IsPromotedAccess(*in):
		return fieldRead{obj: form.Operand(ref.Block, ref.Index, 0), field: in.Field}, true
	case in.Op == ir.OpIndexLoad && len(in.Args) == 2 && !in.Keyed && in.Index > 0 && !form.IsPromotedAccess(*in):
		return fieldRead{obj: form.Operand(ref.Block, ref.Index, 0), elem: in.Index}, true
	}
	return fieldRead{}, false
}

// callOf is the call of the function with the symbol that the value is, through copies.
func (r *resolver) callOf(f *ir.Func, form *irssa.Form, ref irssa.Ref, symbol string) (irssa.Ref, bool) {
	for n := 0; n < 8; n++ {
		if ref.Kind != irssa.RefInstr {
			return ref, false
		}
		in := &f.Blocks[ref.Block].Instrs[ref.Index]
		switch {
		case in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == symbol && len(in.Args) == 1:
			return ref, true
		case in.Op == ir.OpCopy && !in.View && len(in.Args) == 1:
			ref = form.Operand(ref.Block, ref.Index, 0)
		default:
			return ref, false
		}
	}
	return ref, false
}

// objRoot is the alloc of the function that obj is (an array that was loaded from its variable too: `let [a, b] = arr`).
func objRoot(f *ir.Func, form *irssa.Form, obj irssa.Ref) (irssa.Ref, bool) {
	if root, ok := allocRoot(f, form, obj); ok {
		return root, true
	}
	if obj.Kind != irssa.RefInstr {
		return obj, false
	}
	in := &f.Blocks[obj.Block].Instrs[obj.Index]
	if in.Op != ir.OpLoad || len(in.Args) != 1 || form.IsPromotedAccess(*in) {
		return obj, false
	}
	return allocRoot(f, form, form.Operand(obj.Block, obj.Index, 0))
}

// aliasesOf is the alloc and the copies of its address.
func aliasesOf(f *ir.Func, form *irssa.Form, root irssa.Ref) map[irssa.Ref]bool {
	aliases := map[irssa.Ref]bool{root: true}
	for changed := true; changed; {
		changed = false
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && len(in.Args) == 1 && !in.View && aliases[form.Operand(bi, ii, 0)] {
					d := irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}
					if !aliases[d] {
						aliases[d] = true
						changed = true
					}
				}
			}
		}
	}
	return aliases
}

// escapes says whether an alias is returned or is the argument of a φ.
func escapes(f *ir.Func, form *irssa.Form, aliases map[irssa.Ref]bool) bool {
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for k := range blk.Term.Values {
			if aliases[form.Operand(bi, len(blk.Instrs), k)] {
				return true
			}
		}
	}
	for bi := range form.Phis {
		for _, phi := range form.Phis[bi] {
			for _, a := range phi.Args {
				if aliases[a] {
					return true
				}
			}
		}
	}
	return false
}

// anyElem is the elem of a read of any element of an array.
const anyElem = -1

// writtenTo gives the values that are written to the place rd reads, anywhere in f; false when the object is not a variable of
// f that only its fields and elements are read and written through.
func (r *resolver) writtenTo(f *ir.Func, form *irssa.Form, rd fieldRead) ([]irssa.Ref, bool) {
	if rd.iter {
		return r.writtenToIter(f, form, rd)
	}
	return elemsWritten(f, form, rd.obj, rd.field, rd.elem, false)
}

// elemsWritten gives the values written to the field (or to the element elem, anyElem for every element) of the
// variable obj. intoIter lets the array be given to into_iter (a `for` loop over it): the items are read through the
// iterator, which writtenToIter follows.
func elemsWritten(f *ir.Func, form *irssa.Form, obj irssa.Ref, field string, elem int, intoIter bool) ([]irssa.Ref, bool) {
	return elemsWrittenPushed(f, form, obj, field, elem, intoIter, false)
}

// elemsWrittenPushed is elemsWritten, and with pushed the variable may also be given to the push of a list (a pair that is
// made and pushed: the list holds it from then on, and what is written to its fields is what was written before).
func elemsWrittenPushed(f *ir.Func, form *irssa.Form, obj irssa.Ref, field string, elem int, intoIter, pushed bool) ([]irssa.Ref, bool) {
	root, ok := objRoot(f, form, obj)
	if !ok {
		return nil, false
	}
	aliases := aliasesOf(f, form, root)
	var values []irssa.Ref
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for ii := range blk.Instrs {
			in := &blk.Instrs[ii]
			for k := range in.Args {
				if !aliases[form.Operand(bi, ii, k)] {
					continue
				}
				switch {
				case (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && !in.View && k == 0:
				case in.Op == ir.OpLoad && k == 0:
				case in.Op == ir.OpFieldLoad && k == 0 && len(in.Args) == 1:
				case in.Op == ir.OpIndexLoad && k == 0 && !in.Keyed && in.Index > 0:
				case intoIter && in.Op == ir.OpCall && k == 0 && len(in.Args) == 1 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == intoIterSymbol:
				case pushed && in.Op == ir.OpCall && k == 1 && len(in.Args) == 2 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic &&
					(in.Callee.Symbol == "std::vec::Vec::push" || in.Callee.Symbol == "std::collections::vec_deque::VecDeque::push_back"):
				case in.Op == ir.OpFieldStore && k == 0 && len(in.Args) == 2:
					if field != "" && in.Field == field {
						values = append(values, form.Operand(bi, ii, 1))
					}
				case in.Op == ir.OpIndexStore && k == 0 && !in.Keyed && len(in.Args) == 3:
					// an element that is not told apart (Index 0) may be any of them
					if elem != 0 && (elem == anyElem || in.Index == elem || in.Index <= 0) {
						values = append(values, form.Operand(bi, ii, 2))
					}
				default:
					return nil, false
				}
			}
		}
	}
	if escapes(f, form, aliases) {
		return nil, false
	}
	return values, true
}

// writtenToIter gives the values that a `for` loop over an array that is a variable of f reads (the item of the call of
// Iterator::next): the iterator is a variable that holds only what into_iter made of the array, and is read only by next.
func (r *resolver) writtenToIter(f *ir.Func, form *irssa.Form, rd fieldRead) ([]irssa.Ref, bool) {
	iterAddr := form.Operand(rd.obj.Block, rd.obj.Index, 0)
	root, ok := allocRoot(f, form, iterAddr)
	if !ok {
		return nil, false
	}
	aliases := aliasesOf(f, form, root)
	var made []irssa.Ref
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for ii := range blk.Instrs {
			in := &blk.Instrs[ii]
			for k := range in.Args {
				if !aliases[form.Operand(bi, ii, k)] {
					continue
				}
				switch {
				case (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && !in.View && k == 0:
				case in.Op == ir.OpCall && k == 0 && len(in.Args) == 1 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == nextSymbol:
				case in.Op == ir.OpStore && k == 0 && len(in.Args) == 2:
					call, ok := r.callOf(f, form, form.Operand(bi, ii, 1), intoIterSymbol)
					if !ok {
						return nil, false
					}
					made = append(made, call)
				default:
					return nil, false
				}
			}
		}
	}
	if escapes(f, form, aliases) {
		return nil, false
	}
	var values []irssa.Ref
	for _, call := range made {
		vs, ok := elemsWritten(f, form, form.Operand(call.Block, call.Index, 0), "", anyElem, true)
		if !ok {
			return nil, false
		}
		values = append(values, vs...)
	}
	return values, true
}

// funcsOfField follows the read of a field or an element of a variable of f into the functions written there.
func (r *resolver) funcsOfField(f *ir.Func, form *irssa.Form, rd fieldRead, home *ir.Func, out map[ir.FuncID]*found, seen map[funcsKey]bool, depth, via int) {
	values, ok := r.writtenTo(f, form, rd)
	if !ok {
		r.notePartial(ir.ValueWhyUntraced)
		return
	}
	for _, v := range values {
		r.funcsOf(f, v, home, out, seen, depth, via, nil)
	}
}
