package valuecalls

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// The functions that a list in a field holds (`Vec<Box<dyn FnMut(..)>>`, a loop `for f in self.fs.iter_mut() { f(x) }` or
// `(self.fs[i])(x)`) are the values that were pushed to the list of that field, anywhere in the program. As for a field
// (narrow.go), the walk is "only when everything was followed": a list is the one of its field only when every place that
// takes the address of the field does one of the things that are known not to add an element but by push or insert (a
// read, a loop, a length, a view of it, a call of what it holds, a call that gives it to a function of the program that
// only reads it or calls what it takes out: `givenOnlyToCall`), and every store to the field is an empty list. That holds
// for the address of an element and for the address of the list itself (the argument k of the call is the list): a function
// that reads the list adds nothing to it. Anything else (the address given to a function that pushes to it, or to one
// that is not in the program, a list built from other values, `extend`, `append`, a store through a view) stops the walk,
// and the call keeps what it had.

// elemsOf follows the value at ref, a list or a view of one (a slice, an iterator over it), to the values that are its
// elements.
func (t *trace) elemsOf(f *ir.Func, form *irssa.Form, ref irssa.Ref, depth int) {
	if t.fail != "" {
		return
	}
	if depth > maxDepth {
		t.stop(notLimit)
		return
	}
	key := narrowSeen{seenKey{f, ref}, t.cur}
	if t.seenElems[key] {
		return
	}
	if t.seenElems == nil {
		t.seenElems = map[narrowSeen]bool{}
	}
	t.seenElems[key] = true
	if ref.Kind != irssa.RefInstr {
		t.stop(notUnknown)
		return
	}
	in := &f.Blocks[ref.Block].Instrs[ref.Index]
	switch {
	case (in.Op == ir.OpCopy && !in.View || in.Op == ir.OpConvert || in.Op == ir.OpLoad) && len(in.Args) == 1:
		t.elemsOf(f, form, form.Operand(ref.Block, ref.Index, 0), depth)
	case in.Op == ir.OpCall && isListView(in):
		t.elemsOf(f, form, form.Operand(ref.Block, ref.Index, 0), depth)
	case in.Op == ir.OpAddrOf && len(in.Path) == 1 && in.Path[0].Kind == ir.StepField && in.Global == "" && len(in.Args) == 1:
		t.listField(in.Path[0].Field, objType(f, form, form.Operand(ref.Block, ref.Index, 0)), depth)
	case in.Op == ir.OpAlloc && isVecType(string(in.Type)):
		t.localVec(f, form, ref, depth)
	case in.Op == ir.OpParam:
		t.paramElems(f, form, ref, in, depth)
	case in.Op == ir.OpCall && isVecLiteral(in):
		t.literalElems(f, form, ref, depth)
	case in.Op == ir.OpAlloc && !ir.IsEnvType(string(in.Type)):
		// the variable that holds the iterator of a loop: what it is given is the list, or a view of it
		vals, _, ok := t.n.aliasUses(f, form, ref, true)
		if !ok || len(vals) == 0 {
			t.stop(notUnknown)
			return
		}
		for _, v := range vals {
			t.elemsOf(f, form, v, depth)
		}
	default:
		t.stop(notUnknown)
	}
}

// listField gives the elements of the list that the field of that name of the struct of that type holds.
func (t *trace) listField(name, typ string, depth int) {
	if !t.n.closed || isClosureField(name) {
		t.stop(notUnknown)
		return
	}
	lf := t.n.listInfo(name, typ)
	if lf.bad {
		t.stop(notUnknown)
		return
	}
	if t.proj != "" && lf.badField[t.proj] {
		t.stop(notUnknown)
		return
	}
	for _, v := range lf.pushed {
		pfn := t.n.r.fn(v.ref)
		pform := t.n.r.form(pfn)
		if pform == nil {
			t.stop(notUnknown)
			return
		}
		if t.proj != "" {
			// a list of pairs: what is stored to the field of the pair that was pushed
			vals, ok := elemsWrittenPushed(pfn, pform, pform.Operand(v.b, v.i, v.arg), t.proj, 0, false, true)
			if !ok || len(vals) == 0 {
				t.stop(notUnknown)
				return
			}
			proj := t.proj
			t.proj = ""
			for _, val := range vals {
				t.origins(pfn, val, depth)
			}
			t.proj = proj
			if t.fail != "" {
				return
			}
			continue
		}
		t.origins(pfn, pform.Operand(v.b, v.i, v.arg), depth)
		if t.fail != "" {
			return
		}
	}
}

type pushed struct {
	ref  ir.Ref
	b, i int
	arg  int
}

type listFieldInfo struct {
	pushed []pushed
	bad    bool
	// badField: the fields of the elements (a list of pairs) whose address is used in a way that is not known to leave the field as
	// the stores say; the list is read through any other field
	badField map[string]bool
}

// listInfo works out, once for a field, the values pushed to the list that it holds, and whether that is all that is done
// to it.
func (n *narrower) listInfo(name, typ string) *listFieldInfo {
	key := typedField{name, typ}
	if lf := n.lists[key]; lf != nil {
		return lf
	}
	lf := &listFieldInfo{badField: map[string]bool{}}
	if n.lists == nil {
		n.lists = map[typedField]*listFieldInfo{}
	}
	n.lists[key] = lf
	raw := n.fieldInfo(name, typ)
	if raw.deep {
		lf.bad = true // an address with a longer path is taken
		return lf
	}
	for _, st := range raw.stores {
		f := n.r.fn(st.ref)
		form := n.r.form(f)
		if form == nil || !isEmptyList(f, form, form.Operand(st.b, st.i, 1)) {
			lf.bad = true
			return lf
		}
	}
	for _, a := range raw.addrs {
		f := n.r.fn(a.ref)
		form := n.r.form(f)
		if form == nil {
			lf.bad = true
			return lf
		}
		vals, ok := n.listUses(f, form, irssa.Ref{Kind: irssa.RefInstr, Block: a.b, Index: a.i}, 0, lf.badField)
		if !ok {
			lf.bad = true
			return lf
		}
		for _, v := range vals {
			lf.pushed = append(lf.pushed, pushed{a.ref, v.b, v.i, v.arg})
		}
	}
	return lf
}

type listPush struct{ b, i, arg int }

// isEmptyList: the value is the result of `Vec::new()` (through copies).
func isEmptyList(f *ir.Func, form *irssa.Form, ref irssa.Ref) bool {
	for n := 0; n < 8; n++ {
		if ref.Kind != irssa.RefInstr {
			return false
		}
		in := &f.Blocks[ref.Block].Instrs[ref.Index]
		switch {
		case in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && len(in.Args) == 0:
			switch in.Callee.Symbol {
			case "std::vec::Vec::new", "std::collections::vec_deque::VecDeque::new":
				return true
			}
			return false
		case (in.Op == ir.OpCopy && !in.View || in.Op == ir.OpConvert) && len(in.Args) == 1:
			ref = form.Operand(ref.Block, ref.Index, 0)
		default:
			return false
		}
	}
	return false
}

// listUses walks what a function does with the address of a list: it gives the places that push a value to it, and false
// when it does anything that could add an element another way, or that it does not know to be harmless.
func (n *narrower) listUses(f *ir.Func, form *irssa.Form, start irssa.Ref, depth int, badField map[string]bool) ([]listPush, bool) {
	return n.listUsesOpt(f, form, start, depth, badField, nil)
}

// listUsesOpt is listUses that can also be told to take the stores to the variable that holds the list (`let mut fs = Vec::new()`,
// `fs = vec![..]`): they are not an addition to the list but a list of their own, and are given in stores (arg 1 is the value).
func (n *narrower) listUsesOpt(f *ir.Func, form *irssa.Form, start irssa.Ref, depth int, badField map[string]bool, stores *[]listPush) ([]listPush, bool) {
	aliases := map[irssa.Ref]bool{start: true}
	var out []listPush
	for changed := true; changed; {
		changed = false
		out = out[:0]
		if stores != nil {
			*stores = (*stores)[:0]
		}
		add := func(bi, ii int) {
			d := irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii, Dst: 0}
			if !aliases[d] {
				aliases[d] = true
				changed = true
			}
		}
		for bi := range f.Blocks {
			b := &f.Blocks[bi]
			for ii := range b.Instrs {
				in := &b.Instrs[ii]
				if form.IsPromotedAccess(*in) {
					continue
				}
				for k := range in.Args {
					if !aliases[form.Operand(bi, ii, k)] {
						continue
					}
					switch {
					case in.Op == ir.OpLoad && k == 0:
						add(bi, ii)
					case in.Op == ir.OpStore && k == 0 && len(in.Args) == 2 && aliases[form.Operand(bi, ii, 1)]:
						// the variable that holds a view of the list is given it: the other argument says it
					case in.Op == ir.OpStore && k == 1 && len(in.Args) == 2:
						// a view of the list kept in a variable (the iterator of a loop): what is done to the variable is done to the view
						if d := form.Operand(bi, ii, 0); !aliases[d] {
							aliases[d] = true
							changed = true
						}
					case in.Op == ir.OpStore && k == 0 && len(in.Args) == 2 && stores != nil:
						*stores = append(*stores, listPush{bi, ii, 1})
					case (in.Op == ir.OpCopy && !in.View || in.Op == ir.OpConvert) && len(in.Args) == 1:
						add(bi, ii)
					case in.Op == ir.OpFieldLoad && k == 0 && in.Field == someField && len(in.Args) == 1:
						// the item that a loop reads is an element: what is written through it is an element
						add(bi, ii)
					case in.Op == ir.OpAddrOf && k == 0 && len(in.Path) == 1 && in.Path[0].Kind == ir.StepField && in.Global == "" && len(in.Args) == 1 && badField != nil:
						// the address of a field of an item (the closure of a pair `(name, h)` that a loop takes out): the field is read
						// through it, unless the address is used for anything but a call of it
						sub, ok := n.listUses(f, form, irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}, depth, nil)
						if !ok || len(sub) > 0 {
							badField[in.Path[0].Field] = true
						}
					case in.Op == ir.OpCall && k == 0 && isBoxedFnCall(in.Callee):
					case in.Op == ir.OpCall && n.givenOnlyToCall(in, k, depth):
						// the address is given to a function of the program that only calls what it points to
					case in.Op == ir.OpCall && k == 0 && isListView(in):
						add(bi, ii)
					case in.Op == ir.OpCall && k == 0 && isIterNext(in):
						add(bi, ii)
					case in.Op == ir.OpCall && k == 0 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && listReads[in.Callee.Symbol]:
					case in.Op == ir.OpCall && k == 0 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == "std::vec::Vec::push" && len(in.Args) == 2:
						out = append(out, listPush{bi, ii, 1})
					case in.Op == ir.OpCall && k == 0 && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == "std::collections::vec_deque::VecDeque::push_back" && len(in.Args) == 2:
						out = append(out, listPush{bi, ii, 1})
					default:
						return nil, false
					}
				}
			}
			for k := range b.Term.Values {
				if aliases[form.Operand(bi, len(b.Instrs), k)] {
					return nil, false
				}
			}
		}
		for bi := range form.Phis {
			for _, ph := range form.Phis[bi] {
				for _, a := range ph.Args {
					if aliases[a] {
						return nil, false
					}
				}
			}
		}
	}
	return out, true
}

// listReads are the methods of a list that take it by reference and add nothing to it.
var listReads = map[string]bool{
	"std::vec::Vec::len":                               true,
	"std::vec::Vec::is_empty":                          true,
	"std::vec::Vec::clear":                             true,
	"std::vec::Vec::pop":                               true,
	"std::collections::vec_deque::VecDeque::len":       true,
	"std::collections::vec_deque::VecDeque::is_empty":  true,
	"std::collections::vec_deque::VecDeque::pop_front": true,
	"std::collections::vec_deque::VecDeque::clear":     true,
	"std::slice::len":                                  true,
}

// isListView: a call that gives a view of the list it is given (the slice it derefs to, the iterator over it, an item
// of it by index), whose elements are the list's.
func isListView(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || len(in.Args) == 0 {
		return false
	}
	switch in.Callee.Symbol {
	case "std::ops::Deref::deref", "std::ops::DerefMut::deref_mut", "std::slice::iter", "std::slice::iter_mut", "std::iter::Iterator::rev":
		return len(in.Args) == 1
	case "std::ops::Index::index", "std::ops::IndexMut::index_mut":
		return len(in.Args) == 2
	}
	return strings.HasSuffix(in.Callee.Symbol, "::into_iter") && len(in.Args) == 1
}

func isIterNext(in *ir.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == nextSymbol && len(in.Args) == 1
}

func isIndexCall(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || len(in.Args) != 2 {
		return false
	}
	return in.Callee.Symbol == "std::ops::Index::index" || in.Callee.Symbol == "std::ops::IndexMut::index_mut"
}

// itemField follows the field of the item that a loop over a list gives (`for (name, h) in self.hs.iter_mut()`, the item is a
// pair and h is its field "1") to the values that were stored to that field of the pairs that were pushed to the list. It
// reports whether obj is such an item.
func (t *trace) itemField(f *ir.Func, form *irssa.Form, obj irssa.Ref, field string, depth int) bool {
	for n := 0; n < 8; n++ {
		if obj.Kind != irssa.RefInstr {
			return false
		}
		in := &f.Blocks[obj.Block].Instrs[obj.Index]
		switch {
		case in.Op == ir.OpCopy && !in.View && len(in.Args) == 1:
			obj = form.Operand(obj.Block, obj.Index, 0)
			continue
		case in.Op == ir.OpFieldLoad && in.Field == someField && len(in.Args) == 1 && !form.IsPromotedAccess(*in):
			call, ok := t.n.r.callOf(f, form, form.Operand(obj.Block, obj.Index, 0), nextSymbol)
			if !ok {
				return false
			}
			// when the pairs cannot be followed, the field is read as any field of that name (t.field), as it was before
			snap := t.snapshot()
			saved, savedSeen := t.proj, t.seenElems
			t.proj, t.seenElems = field, nil
			t.elemsOf(f, form, form.Operand(call.Block, call.Index, 0), depth)
			t.proj, t.seenElems = saved, savedSeen
			if t.fail != "" {
				t.restore(snap)
				return false
			}
			return true
		}
		return false
	}
	return false
}

// givenOnlyToCall says whether the argument k of the static call is a parameter of a function of the program that does nothing with
// it but call what it points to (or give it on, to a function that does the same): `fn invoke(h: &mut Handler, ..) { h(..) }`.
func (n *narrower) givenOnlyToCall(in *ir.Instr, k, depth int) bool {
	if depth > maxDepth || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	callee := n.bodyOf(in)
	if callee == nil {
		return false
	}
	cform := n.r.form(callee)
	if cform == nil {
		return false
	}
	for bi := range callee.Blocks {
		for ii := range callee.Blocks[bi].Instrs {
			p := &callee.Blocks[bi].Instrs[ii]
			if p.Op != ir.OpParam || p.Index != k {
				continue
			}
			pushes, ok := n.listUses(callee, cform, irssa.Ref{Kind: irssa.RefInstr, Block: bi, Index: ii}, depth+1, nil)
			return ok && len(pushes) == 0
		}
	}
	return false
}

// traceState is what a walk has found so far, to be taken back when a way of following a value does not come to an end.
type traceState struct {
	found map[ir.FuncID]bool
	via   map[ir.FuncID]int
	named []string
	basis string
	seen  map[narrowSeen]bool
}

func (t *trace) snapshot() traceState {
	s := traceState{found: map[ir.FuncID]bool{}, via: map[ir.FuncID]int{}, named: append([]string(nil), t.named...), basis: t.basis, seen: make(map[narrowSeen]bool, len(t.seen))}
	for k, v := range t.seen {
		s.seen[k] = v
	}
	for k, v := range t.found {
		s.found[k] = v
	}
	for k, v := range t.via {
		s.via[k] = v
	}
	return s
}

func (t *trace) restore(s traceState) {
	t.found, t.via, t.named, t.basis, t.seen, t.fail = s.found, s.via, s.named, s.basis, s.seen, ""
}
