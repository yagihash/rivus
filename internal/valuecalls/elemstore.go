package valuecalls

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// The call graph of the extractor of Go (VTA) has one node for all the elements of an array: a call of a function read
// from an element (`g[0]()`) has as candidates every function that was put in any element of any array of that type.
// When the element is named by a constant (ir.Instr.Index of the index_load) and the array is a variable of the function
// that only this function reads and writes, the functions that the element may hold where it is read are known: the
// writes of that element (or of the whole array) that reach the read, on each path back from it. The candidates are
// narrowed to those.
//
// It gives up, and the call keeps the candidates of the extractor, at the first thing it cannot follow: an element named
// by an index that is not a constant (an index_store of any element), the address of the array going anywhere but to a
// load, a store or an index_load / index_store (a call, a field, a slice of it, a closure, a return), a value that is
// not a function made right there (a parameter, the result of a call, a field), a narrowing that would leave no
// candidate or one that the extractor did not give.

// maxElemDepth is how many whole-array copies (`g := fs`) the walk follows back.
const maxElemDepth = 4

// narrowElem narrows the candidates cs of the call of the value root (in fn) when the value is an element read by a
// constant index; cs as it is when it cannot.
func (r *resolver) narrowElem(fn *ir.Func, form *irssa.Form, root irssa.Ref, cs []ir.FuncID) []ir.FuncID {
	if len(cs) < 2 || root.Kind != irssa.RefInstr {
		return cs
	}
	in := &fn.Blocks[root.Block].Instrs[root.Index]
	if in.Op != ir.OpIndexLoad || in.Keyed || in.Index <= 0 || len(in.Args) != 2 {
		return cs
	}
	w := elemWalk{r: r, f: fn, form: form}
	values, ok := w.elemOf(form.Operand(root.Block, root.Index, 0), in.Index, root.Block, root.Index, 0)
	if !ok {
		return cs
	}
	got := map[ir.FuncID]bool{}
	for _, v := range values {
		if !w.closuresOf(v, got) {
			return cs
		}
	}
	var keep []ir.FuncID
	for _, id := range cs {
		if got[id] {
			keep = append(keep, id)
			delete(got, id)
		}
	}
	if len(keep) == 0 || len(got) > 0 {
		return cs
	}
	return keep
}

type elemWalk struct {
	r    *resolver
	f    *ir.Func
	form *irssa.Form
}

// elemOf gives the values that the element (k+1 = idx) of the array arr may hold at the instruction (b, i): arr is the
// address of a variable of the function (an alloc), or an array value that was loaded from one.
func (w *elemWalk) elemOf(arr irssa.Ref, idx, b, i, depth int) ([]irssa.Ref, bool) {
	if depth > maxElemDepth || arr.Kind != irssa.RefInstr {
		return nil, false
	}
	if isAlloc(w.f, w.form, arr) {
		return w.storedElem(arr, idx, b, i, depth)
	}
	in := &w.f.Blocks[arr.Block].Instrs[arr.Index]
	if in.Op == ir.OpLoad && len(in.Args) == 1 && !w.form.IsPromotedAccess(*in) {
		addr := w.form.Operand(arr.Block, arr.Index, 0)
		if isAlloc(w.f, w.form, addr) {
			return w.storedElem(addr, idx, arr.Block, arr.Index, depth)
		}
	}
	return nil, false
}

type instrAt struct{ b, i int }

// storedElem gives the values that the element (k+1 = idx) of the variable alloc may hold at (b, i): the nearest write
// of it on each path back, a store of the element or of the whole array (whose element is followed back in turn). A
// path that reaches the start of the function, or the alloc itself, writes nothing (the zero value: no function).
//
// The walk stops at the alloc because an alloc gives a new variable, holding the zero value, each time it runs (an
// ssa.Alloc of Go, also in a loop): a write of the iteration before, through the back edge, was to the variable of that
// iteration. The address read and written at (b, i) is the one of the alloc's last run as long as it goes through copies
// only (a definition in SSA form is the one of its last run); one that goes through a φ (a variable that more than one
// instruction writes) may be of an earlier run, and the walk gives up.
func (w *elemWalk) storedElem(alloc irssa.Ref, idx, b, i, depth int) ([]irssa.Ref, bool) {
	f, form := w.f, w.form
	start, ok := allocRoot(f, form, alloc)
	if !ok {
		return nil, false
	}
	// Grow from the root, not from alloc: alloc may be one copy of it, and a write through another copy is a write too.
	aliases := map[irssa.Ref]bool{start: true}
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
	writes := map[instrAt]bool{}
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for ii := range blk.Instrs {
			in := &blk.Instrs[ii]
			for k := range in.Args {
				if !aliases[form.Operand(bi, ii, k)] {
					continue
				}
				switch {
				case (in.Op == ir.OpCopy || in.Op == ir.OpConvert) && !in.View:
				case in.Op == ir.OpLoad && k == 0, in.Op == ir.OpIndexLoad && k == 0 && !in.Keyed:
				case in.Op == ir.OpStore && k == 0:
					writes[instrAt{bi, ii}] = true
				case in.Op == ir.OpIndexStore && k == 0 && !in.Keyed && in.Index > 0:
					if in.Index == idx {
						writes[instrAt{bi, ii}] = true
					}
				default:
					return nil, false
				}
			}
		}
		for k := range blk.Term.Values {
			if aliases[form.Operand(bi, len(blk.Instrs), k)] {
				return nil, false
			}
		}
	}
	for bi := range form.Phis {
		for _, phi := range form.Phis[bi] {
			for _, a := range phi.Args {
				if aliases[a] {
					return nil, false
				}
			}
		}
	}
	preds := make([][]int, len(f.Blocks))
	for bi := range f.Blocks {
		for _, e := range f.Blocks[bi].Succs {
			if int(e.To) >= 0 && int(e.To) < len(f.Blocks) {
				preds[e.To] = append(preds[e.To], bi)
			}
		}
	}
	chosen := map[instrAt]bool{}
	var order []instrAt
	seen := map[int]bool{}
	var back func(b, from int)
	back = func(b, from int) {
		for i := from; i >= 0; i-- {
			if b == start.Block && i == start.Index {
				return // the zero value of a new variable
			}
			if at := (instrAt{b, i}); writes[at] {
				if !chosen[at] {
					chosen[at] = true
					order = append(order, at)
				}
				return
			}
		}
		if seen[b] {
			return
		}
		seen[b] = true
		for _, p := range preds[b] {
			back(p, len(f.Blocks[p].Instrs)-1)
		}
	}
	back(b, i-1)
	var values []irssa.Ref
	for _, at := range order {
		in := &f.Blocks[at.b].Instrs[at.i]
		if in.Op == ir.OpIndexStore {
			values = append(values, form.Operand(at.b, at.i, 2))
			continue
		}
		vs, ok := w.elemOf(form.Operand(at.b, at.i, 1), idx, at.b, at.i, depth+1)
		if !ok {
			return nil, false
		}
		values = append(values, vs...)
	}
	return values, true
}

// allocRoot is the alloc instruction whose address ref is, through copies; false when it is not one, or it is an alloc
// that became a variable of the SSA form.
func allocRoot(f *ir.Func, form *irssa.Form, ref irssa.Ref) (irssa.Ref, bool) {
	for n := 0; n < 8; n++ {
		if ref.Kind != irssa.RefInstr {
			return ref, false
		}
		in := &f.Blocks[ref.Block].Instrs[ref.Index]
		switch {
		case in.Op == ir.OpAlloc:
			return ref, !form.IsPromotedAccess(*in)
		case in.Op == ir.OpCopy && !in.View && len(in.Args) == 1:
			ref = form.Operand(ref.Block, ref.Index, 0)
		default:
			return ref, false
		}
	}
	return ref, false
}

// closuresOf adds to got the functions that the value is, through copies and φ functions, when each is a function made
// right there; false for anything else (a parameter, the result of a call, a load).
func (w *elemWalk) closuresOf(ref irssa.Ref, got map[ir.FuncID]bool) bool {
	seen := map[irssa.Ref]bool{}
	var walk func(ref irssa.Ref) bool
	walk = func(ref irssa.Ref) bool {
		if seen[ref] {
			return true
		}
		seen[ref] = true
		k, in, from := w.r.classify(w.f, w.form, ref)
		switch k {
		case refClosure:
			got[in.Func] = true
			return true
		case refFrom:
			for _, a := range from {
				if !walk(a) {
					return false
				}
			}
			return true
		}
		return false
	}
	return walk(ref)
}
