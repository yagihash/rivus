package valuecalls

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// The functions in a list that is not a field of a struct (`let fs: Vec<Box<dyn Fn(..)>> = vec![..]; for f in fs.iter() { f(x) }`,
// or `fn run(fs: &Vec<..>)` with a caller that gives `&vec![..]`) are the elements that the list was made of: the ones of the
// `vec![..]` literal (or of `Vec::new()` and the pushes to it), and, for a parameter, the elements of the list that each caller gives.
// As for the list of a field (boxedelems.go) the walk is "only when everything was followed": a variable or a parameter whose
// list is given to anything that is not known to leave it as it is (listUses) stops the walk, and so does a callee that pushes to
// the list it was given. A list of pairs (t.proj) is not followed here.

func isVecType(t string) bool { return t == "std::vec::Vec" || strings.HasPrefix(t, "std::vec::Vec<") }

// isVecLiteral: the call that turns the box that `vec![a, b]` fills into the list.
func isVecLiteral(in *ir.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic &&
		in.Callee.Symbol == "std::boxed::box_assume_init_into_vec_unsafe" && len(in.Args) == 1
}

// localVec gives the elements of the list that a variable of the function holds: what is stored to it (a literal, a list that
// the function was given, an empty list) and what is pushed to it.
func (t *trace) localVec(f *ir.Func, form *irssa.Form, ref irssa.Ref, depth int) {
	if t.proj != "" {
		t.stop(notUnknown)
		return
	}
	var stores []listPush
	pushes, ok := t.n.listUsesOpt(f, form, ref, 0, nil, &stores)
	if !ok || len(stores) == 0 {
		t.stop(notUnknown)
		return
	}
	for _, s := range stores {
		val := form.Operand(s.b, s.i, s.arg)
		if isEmptyList(f, form, val) {
			continue
		}
		t.elemsOf(f, form, val, depth)
		if t.fail != "" {
			return
		}
	}
	for _, p := range pushes {
		t.origins(f, form.Operand(p.b, p.i, p.arg), depth)
		if t.fail != "" {
			return
		}
	}
}

// paramElems gives the elements of the list that a parameter is: the elements of the list of each caller. A function that adds
// to the list that it was given makes elements that the callers do not have.
func (t *trace) paramElems(f *ir.Func, form *irssa.Form, ref irssa.Ref, in *ir.Instr, depth int) {
	if t.proj != "" || in.Index >= declared(f) {
		t.stop(notUnknown)
		return
	}
	pushes, ok := t.n.listUses(f, form, ref, 0, nil)
	if !ok || len(pushes) > 0 {
		t.stop(notUnknown)
		return
	}
	t.paramWith(f, in.Index, depth, func(cfn *ir.Func, cf *irssa.Form, arg irssa.Ref, d int) { t.elemsOf(cfn, cf, arg, d) })
}

// literalElems gives the elements of `vec![a, b]`. The macro makes a box of an array that is not filled yet
// (`Box::new_uninit`), stores the array in the `value` of it, fills the array element by element, and turns the box into the list.
func (t *trace) literalElems(f *ir.Func, form *irssa.Form, ref irssa.Ref, depth int) {
	if t.proj != "" {
		t.stop(notUnknown)
		return
	}
	box := form.Operand(ref.Block, ref.Index, 0)
	for n := 0; n < 8 && box.Kind == irssa.RefInstr; n++ {
		bi := &f.Blocks[box.Block].Instrs[box.Index]
		if bi.Op == ir.OpCopy && !bi.View && len(bi.Args) == 1 {
			box = form.Operand(box.Block, box.Index, 0)
			continue
		}
		break
	}
	if box.Kind != irssa.RefInstr {
		t.stop(notUnknown)
		return
	}
	if u := &f.Blocks[box.Block].Instrs[box.Index]; u.Op != ir.OpCall || u.Callee == nil || u.Callee.Kind != ir.CalleeStatic || u.Callee.Symbol != "std::boxed::Box::new_uninit" {
		t.stop(notUnknown)
		return
	}
	// what the box is converted to, to take the address of its content
	alias := map[irssa.Ref]bool{box: true}
	for changed := true; changed; {
		changed = false
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				d := irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}
				if alias[d] || len(in.Args) != 1 || form.IsPromotedAccess(*in) {
					continue
				}
				if (in.Op == ir.OpCopy && !in.View || in.Op == ir.OpConvert) && alias[form.Operand(bi, ii, 0)] {
					alias[d] = true
					changed = true
				}
			}
		}
	}
	addrs := map[irssa.Ref]bool{}
	for bi := range f.Blocks {
		for ii := range f.Blocks[bi].Instrs {
			in := &f.Blocks[bi].Instrs[ii]
			if in.Op == ir.OpAddrOf && len(in.Path) == 1 && in.Path[0].Kind == ir.StepField && in.Path[0].Field == "value" && in.Global == "" &&
				len(in.Args) == 1 && alias[form.Operand(bi, ii, 0)] && !form.IsPromotedAccess(*in) {
				addrs[irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}] = true
			}
		}
	}
	var arr irssa.Ref
	arrs := 0
	for bi := range f.Blocks {
		for ii := range f.Blocks[bi].Instrs {
			in := &f.Blocks[bi].Instrs[ii]
			if in.Op == ir.OpFieldStore && in.Field == "value" && len(in.Args) == 2 && addrs[form.Operand(bi, ii, 0)] && !form.IsPromotedAccess(*in) {
				arr = form.Operand(bi, ii, 1)
				arrs++
			}
		}
	}
	if arrs != 1 || arr.Kind != irssa.RefInstr || f.Blocks[arr.Block].Instrs[arr.Index].Op != ir.OpAlloc {
		t.stop(notUnknown)
		return
	}
	var elems []irssa.Ref
	for bi := range f.Blocks {
		for ii := range f.Blocks[bi].Instrs {
			in := &f.Blocks[bi].Instrs[ii]
			if in.Op == ir.OpIndexStore && len(in.Args) == 3 && form.Operand(bi, ii, 0) == arr && !form.IsPromotedAccess(*in) {
				elems = append(elems, form.Operand(bi, ii, 2))
			}
		}
	}
	if len(elems) == 0 {
		t.stop(notUnknown)
		return
	}
	for _, e := range elems {
		t.origins(f, e, depth)
		if t.fail != "" {
			return
		}
	}
}
