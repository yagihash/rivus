package valuecalls

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// The call graph of the extractor of Go (VTA) has one node for all the elements of the slices of a type, and one for all
// the values sent on the channels of a type: a call of a function read from a slice (`fs[0]()`, `fs = append(fs, func()
// {...})` in a loop) or received from a channel (`g := <-ch; g()`) has as candidates every function that was put in any
// slice, or sent on any channel, of that type in the program.
//
// When the slice or the channel is a value made in the function (a nil slice and what append makes of it, make) that only
// this function uses, the functions it may hold are the ones that the function puts in it: the elements of the appends
// and the writes of an element (a slice), the values sent (a channel). The candidates are narrowed to those. It is not
// told which element is read, nor where: every function put in the slice anywhere in the function stays a candidate
// (the loop of `fs = append(fs, ...)` puts the closure of each iteration in it).
//
// It gives up, and the call keeps the candidates of the extractor, at the first thing it cannot follow: a slice or a
// channel that comes from elsewhere (a parameter, a field, the result of a call, a load from memory), one that goes
// anywhere but to a read, a write of an element, an append, a send, a receive, len, cap or close (a call, a store to
// memory, a slice of it, a closure, a return), an append of the elements of another slice (`append(fs, gs...)`), a value
// that is not a function made right there (a parameter, the result of a call, a field), a narrowing that would leave no
// candidate or one that the extractor did not give.

// narrowLocal narrows the candidates cs of the call of the value root (in fn) when the value is read from a slice, or
// received from a channel, that the function makes and keeps to itself; cs as it is when it cannot. elems is set when it
// narrowed them and the slice or the channel may hold more than one value (more than one is put in it, or one is put in
// it in a loop): which one the call reads is not told apart, so the closures of a loop are one, with the values that
// each iteration gave them (ir.Callee.ValueElems).
func (r *resolver) narrowLocal(fn *ir.Func, form *irssa.Form, root irssa.Ref, cs []ir.FuncID) (_ []ir.FuncID, elems bool) {
	if len(cs) < 2 || root.Kind != irssa.RefInstr {
		return cs, false
	}
	in := &fn.Blocks[root.Block].Instrs[root.Index]
	w := &localWalk{f: fn, form: form}
	var puts []localPut
	ok := false
	switch {
	case in.Op == ir.OpIndexLoad && !in.Keyed && len(in.Args) == 2:
		puts, ok = w.held(form.Operand(root.Block, root.Index, 0), false)
	// the value is the first result of a receive, with ok (a range over the channel, a case of a select) or without
	case isStaticCall(in, "chan.recv") && len(in.Args) == 1 && root.Dst == 0:
		puts, ok = w.held(form.Operand(root.Block, root.Index, 0), true)
	}
	if !ok {
		return cs, false
	}
	ew := elemWalk{r: r, f: fn, form: form}
	got := map[ir.FuncID]bool{}
	for _, p := range puts {
		if !ew.closuresOf(p.value, got) {
			return cs, false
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
		return cs, false
	}
	elems = len(puts) > 1
	for _, p := range puts {
		elems = elems || inLoop(fn, p.block)
	}
	return keep, elems
}

// localPut is a value put in a slice or sent on a channel, in the block where it is put.
type localPut struct {
	value irssa.Ref
	block int
}

// inLoop says whether the block b may run again after it ran (it is on a cycle of the graph of the blocks).
func inLoop(f *ir.Func, b int) bool {
	seen := map[int]bool{}
	work := []int{b}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		for _, e := range f.Blocks[x].Succs {
			to := int(e.To)
			if to == b {
				return true
			}
			if to >= 0 && to < len(f.Blocks) && !seen[to] {
				seen[to] = true
				work = append(work, to)
			}
		}
	}
	return false
}

func isStaticCall(in *ir.Instr, sym string) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == sym
}

// localUse is a place where a value is used: the operand k of the instruction (b, i) (i = len(Instrs): the terminator),
// or an argument of the φ phi.
type localUse struct {
	b, i, k int
	phi     *irssa.Ref
}

type localWalk struct {
	f    *ir.Func
	form *irssa.Form
	uses map[irssa.Ref][]localUse
}

func (w *localWalk) index() {
	f, form := w.f, w.form
	w.uses = map[irssa.Ref][]localUse{}
	for bi := range f.Blocks {
		blk := &f.Blocks[bi]
		for ii := range blk.Instrs {
			in := &blk.Instrs[ii]
			if in.Op == ir.OpLoad && form.IsPromotedAccess(*in) {
				continue // the value the variable has there: its uses are those of the load's destination, which the form resolves
			}
			for k := range in.Args {
				ref := form.Operand(bi, ii, k)
				w.uses[ref] = append(w.uses[ref], localUse{b: bi, i: ii, k: k})
			}
		}
		for k := range blk.Term.Values {
			ref := form.Operand(bi, len(blk.Instrs), k)
			w.uses[ref] = append(w.uses[ref], localUse{b: bi, i: len(blk.Instrs), k: k})
		}
	}
	for bi := range form.Phis {
		for _, ph := range form.Phis[bi] {
			at := irssa.Ref{Kind: irssa.RefPhi, Block: bi, Var: ph.Var}
			for _, a := range ph.Args {
				w.uses[a] = append(w.uses[a], localUse{phi: &at})
			}
		}
	}
}

func instrRef(b, i int) irssa.Ref { return irssa.Ref{Kind: irssa.RefInstr, Block: b, Index: i} }

// held gives the values put in the slice (or sent on the channel, when ch) that start is: every value of the function
// that is the same slice (or channel) is found, through copies, φ functions and appends, back to where it is made and
// forward to where it is used, and the values put in any of them are given. false when one comes from, or goes to,
// somewhere it cannot follow.
func (w *localWalk) held(start irssa.Ref, ch bool) ([]localPut, bool) {
	if w.uses == nil {
		w.index()
	}
	f, form := w.f, w.form
	set := map[irssa.Ref]bool{}
	work := []irssa.Ref{}
	grow := func(ref irssa.Ref) {
		if !set[ref] {
			set[ref] = true
			work = append(work, ref)
		}
	}
	grow(start)
	var values []localPut
	for len(work) > 0 {
		ref := work[len(work)-1]
		work = work[:len(work)-1]
		// where it comes from
		switch ref.Kind {
		case irssa.RefZero:
			// a nil slice or channel: holds nothing
		case irssa.RefPhi:
			found := false
			for _, ph := range form.Phis[ref.Block] {
				if ph.Var == ref.Var {
					found = true
					for _, a := range ph.Args {
						grow(a)
					}
				}
			}
			if !found {
				return nil, false
			}
		case irssa.RefInstr:
			in := &f.Blocks[ref.Block].Instrs[ref.Index]
			switch {
			case in.Op == ir.OpAlloc && !form.IsPromotedAccess(*in):
				// made here (make): its uses, below, show that it is used as the slice or the channel, not as the address
				// of a variable
			case in.Op == ir.OpCopy && !in.View && len(in.Args) == 1:
				grow(form.Operand(ref.Block, ref.Index, 0))
			case !ch && in.Op == ir.OpCopy && in.View && len(in.Args) == 1:
				// made here: the array of make or of a composite literal, whose slice this is
				vs, ok := w.array(ref, -1)
				if !ok {
					return nil, false
				}
				values = append(values, vs...)
			case !ch && isStaticCall(in, "builtin.append") && ref.Dst == 0 && len(in.Args) >= 1:
				grow(form.Operand(ref.Block, ref.Index, 0))
				for k := 1; k < len(in.Args); k++ {
					vs, ok := w.varargs(ref.Block, ref.Index, k)
					if !ok {
						return nil, false
					}
					values = append(values, vs...)
				}
			default:
				return nil, false
			}
		default:
			return nil, false
		}
		// where it goes
		for _, u := range w.uses[ref] {
			if u.phi != nil {
				grow(*u.phi)
				continue
			}
			if u.i == len(f.Blocks[u.b].Instrs) {
				return nil, false // returned, thrown, or the condition of a branch
			}
			in := &f.Blocks[u.b].Instrs[u.i]
			switch {
			case in.Op == ir.OpStore && u.k == 1 && form.IsPromotedAccess(*in):
				// kept in a variable of the SSA form: its reads are this value
			case in.Op == ir.OpCopy && !in.View && len(in.Args) == 1:
				grow(instrRef(u.b, u.i))
			case isStaticCall(in, "builtin.len") || isStaticCall(in, "builtin.cap"):
			case !ch && in.Op == ir.OpIndexLoad && u.k == 0 && !in.Keyed:
			case !ch && in.Op == ir.OpIndexStore && u.k == 0 && !in.Keyed && len(in.Args) == 3:
				values = append(values, localPut{form.Operand(u.b, u.i, 2), u.b})
			case !ch && isStaticCall(in, "builtin.append") && u.k == 0 && len(in.Dsts) == 1:
				grow(instrRef(u.b, u.i))
			case ch && isStaticCall(in, "chan.send") && u.k == 0 && len(in.Args) == 2:
				values = append(values, localPut{form.Operand(u.b, u.i, 1), u.b})
			case ch && isStaticCall(in, "chan.recv") && u.k == 0:
			case ch && isStaticCall(in, "builtin.close"):
			default:
				return nil, false
			}
		}
	}
	return values, true
}

// varargs gives the elements of the operand k of the append (b, i) when it is the array that the call made for its
// variadic part (`append(fs, f)`), given to this append and nowhere else. They are put in the slice by the append.
func (w *localWalk) varargs(b, i, k int) ([]localPut, bool) {
	view := w.form.Operand(b, i, k)
	if us := w.uses[view]; len(us) != 1 || us[0].phi != nil || us[0].b != b || us[0].i != i || us[0].k != k {
		return nil, false
	}
	return w.array(view, b)
}

// array gives the elements of the array whose slice view is (a copy that is a view): the array is an alloc of the
// function (make, a composite literal, the variadic part of a call), written by index_store only, and view is its only
// slice. The elements are put where they are written, or, when at is not -1, in the block at.
func (w *localWalk) array(view irssa.Ref, at int) ([]localPut, bool) {
	f, form := w.f, w.form
	if view.Kind != irssa.RefInstr {
		return nil, false
	}
	cp := &f.Blocks[view.Block].Instrs[view.Index]
	if cp.Op != ir.OpCopy || !cp.View || len(cp.Args) != 1 {
		return nil, false
	}
	arr := form.Operand(view.Block, view.Index, 0)
	if arr.Kind != irssa.RefInstr {
		return nil, false
	}
	if a := &f.Blocks[arr.Block].Instrs[arr.Index]; a.Op != ir.OpAlloc || form.IsPromotedAccess(*a) {
		return nil, false
	}
	var values []localPut
	for _, u := range w.uses[arr] {
		if u.phi != nil || u.i == len(f.Blocks[u.b].Instrs) {
			return nil, false
		}
		in := &f.Blocks[u.b].Instrs[u.i]
		switch {
		case u.b == view.Block && u.i == view.Index:
		case in.Op == ir.OpIndexStore && u.k == 0 && !in.Keyed && len(in.Args) == 3:
			put := localPut{form.Operand(u.b, u.i, 2), u.b}
			if at >= 0 {
				put.block = at
			}
			values = append(values, put)
		default:
			return nil, false
		}
	}
	return values, true
}
