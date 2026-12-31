package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The elements of a Vec of pairs that a loop finds by the key have the cells of keys of keyedelem.go in Rust too:
//
//	for e in es { if e.0 == want { return e.1.clone(); } }      // e.1 is read from es[=s:k]/1 where want is the constant k
//
// MIR writes the comparison as a call of `PartialEq::eq` on the addresses of the two sides (`eq(&e.0, &want)`) and the branch as
// `eq(..) == 0`, whose true edge is the elements that differ: the key is equal on the false edge, the reverse of Go and Dart. The
// element is what `Iterator::next` of the iterator that `into_iter` of the slice made gave (the Some.0 of its result), and a read is
// the address of one of its fields (`addr_of(e, .1)`), not a field_load, so the read is the cells that the address names
// (keyedAddrLocs). The key is a constant or a parameter that is written once (a caller's constant gives the cell: funcspec_const.go).
// The elements that a literal puts in a `vec![..]` have their key from the store of their key field, which may be in another block
// than the one that stores the element (literalKeySeg).
//
// What it relies on, as keyedelem.go does: the key field of an element is not written after it is made (dropRustKeyWrites gives the
// type up) and a key that is not known is "[]". A write through a `&mut` of an element may not land in the cells, so where the
// program makes one, a read sees every cell of the keys and the element as it is read without them (rustMutRefTypes). The loop is the shape that rivus-bench's lookup--find and lookup--miss have; an
// `iter().find(..)`, an index or a `HashMap` is not one.

// symPartialEqEq is the comparison of two values that MIR makes of `a == b` where the type is not a number.
const symPartialEqEq = "std::cmp::PartialEq::eq"

func isIntConst(v *sg.Value, text string) bool {
	return v != nil && v.Kind == sg.KConst && v.Const != nil && v.Const.Kind == ir.ConstInt && v.Const.Value == text
}

// onceStored is the value that the local variable v holds, when it is written once (`let want = ..` of a parameter): the alloc and
// its one store. A value that is not an alloc is itself.
func onceStored(v *sg.Value, uses map[*sg.Value][]*sg.Instr) *sg.Value {
	v = throughCopies(v)
	if v.Instr == nil || v.Instr.Op != ir.OpAlloc {
		return v
	}
	var from *sg.Value
	for _, u := range uses[v] {
		if u.Op == ir.OpStore && len(u.Args) == 2 && u.Args[0] == v {
			if from != nil {
				return nil
			}
			from = u.Args[1]
		}
	}
	if from == nil {
		return nil
	}
	return throughCopies(from)
}

// rustLoopElem is the slice that the loop `for e in xs` reads and the element, when e is what Iterator::next of the iterator of xs
// gave.
func rustLoopElem(e *sg.Value, uses map[*sg.Value][]*sg.Instr) (elem, slice *sg.Value) {
	e = throughCopies(e)
	if e.Instr == nil || e.Instr.Op != ir.OpFieldLoad || e.Instr.IR == nil || e.Instr.IR.Field != "Some.0" || len(e.Instr.Args) != 1 {
		return nil, nil
	}
	nx := throughCopies(e.Instr.Args[0])
	if nx.Instr == nil || nx.Instr.Op != ir.OpCall || nx.Instr.Callee == nil || nx.Instr.Callee.Symbol != "std::iter::Iterator::next" || len(nx.Instr.Args) != 1 {
		return nil, nil
	}
	iter := onceStoredCall(nx.Instr.Args[0], uses)
	if iter == nil || iter.Callee == nil || iter.Callee.Symbol != "std::iter::IntoIterator::into_iter" || len(iter.Args) != 1 || iter.Args[0] == nil {
		return nil, nil
	}
	return e, throughCopies(iter.Args[0])
}

// onceStoredCall is the call whose result the iterator variable v holds.
func onceStoredCall(v *sg.Value, uses map[*sg.Value][]*sg.Instr) *sg.Instr {
	from := onceStored(v, uses)
	if from == nil || from.Instr == nil || from.Instr.Op != ir.OpCall || from.Index != 0 {
		return nil
	}
	return from.Instr
}

// findRustKeyedCands finds the branches of fn that compare a field of the element of a loop with a key.
func findRustKeyedCands(canon ir.TypeCanon, fn *sg.Func) []keyedCand {
	var out []keyedCand
	var uses map[*sg.Value][]*sg.Instr
	for _, b := range fn.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpBranch || len(t.Args) != 1 || t.Args[0] == nil || t.Args[0].Instr == nil {
			continue
		}
		c := t.Args[0].Instr
		if c.Op != ir.OpBinop || c.IR == nil || c.IR.Operator != "==" || len(c.Args) != 2 || !isIntConst(c.Args[1], "0") {
			continue
		}
		eq := throughCopies(c.Args[0]).Instr
		if eq == nil || eq.Op != ir.OpCall || eq.Callee == nil || eq.Callee.Symbol != symPartialEqEq || len(eq.Args) != 2 || eq.Args[0] == nil || eq.Args[1] == nil {
			continue
		}
		var to *sg.Block
		for k, ed := range b.Edges {
			if ed.Kind == ir.EdgeFalse && k < len(b.Succs) {
				to = b.Succs[k] // eq gave 1: the two are equal
			}
		}
		if to == nil || len(to.Preds) != 1 {
			continue
		}
		for side := 0; side < 2; side++ {
			a := throughCopies(eq.Args[side])
			if a.Instr == nil || a.Instr.Op != ir.OpAddrOf || a.Instr.IR == nil || len(a.Instr.Args) != 1 || len(a.Instr.IR.Path) != 1 || a.Instr.IR.Path[0].Kind != ir.StepField {
				continue
			}
			if uses == nil {
				uses = usesOf(fn)
			}
			elem, slice := rustLoopElem(a.Instr.Args[0], uses)
			if elem == nil {
				continue
			}
			typ := ir.TypeID(strings.TrimPrefix(strings.TrimPrefix(string(a.Instr.Args[0].Type), "&mut "), "&"))
			if typ == "" || strings.HasPrefix(string(typ), "*") {
				continue
			}
			key := onceStored(eq.Args[1-side], uses)
			if key == nil {
				continue
			}
			seg := constKeySeg(key)
			if seg == "" && (key.Kind != sg.KParam || key.Func != fn) {
				continue
			}
			if seg != "" {
				key = nil
			}
			out = append(out, keyedCand{elemNameOf(canon, typ), a.Instr.IR.Path[0].Field, seg, key, elem, slice, to, fn, false})
		}
	}
	return out
}

// rustFieldRead says whether the instruction is a read of a field of the element e other than its key field: the address of it.
func rustFieldRead(in *sg.Instr, elem *sg.Value, keyField string) bool {
	return in.Op == ir.OpAddrOf && in.IR != nil && len(in.Args) == 1 && in.Args[0] != nil && len(in.IR.Path) > 0 &&
		in.IR.Path[0].Kind == ir.StepField && in.IR.Path[0].Field != keyField && throughCopies(in.Args[0]) == elem
}

// keyedAddrLocs are the cells that the address of a field of an element names, where a branch decided the key of the element (nil
// for the other addresses): the field of the cell of the key, or, for a widened read, of every cell of the keys and the location
// that the address names without them.
func (s *state) keyedAddrLocs(in *sg.Instr) []Loc {
	if !s.hasKeyedElems() || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangRust {
		return nil
	}
	ke := s.eng.keyedElemsOf()
	if ke == nil {
		return nil
	}
	r, ok := ke.reads[in]
	if !ok {
		return nil
	}
	seg := r.seg
	switch {
	case r.widen:
		seg = "[]" // the key too may have been written through the `&mut`
	case r.key != nil:
		if seg = s.keySegOf(r.key); seg == "" {
			// no constant is given: any key, which is every cell of the keys. The generic read of the element (below the iterator's
			// Some.0) does not see them: the cells of a Vec of keyed elements are not under it
			s.noteKeyParam(r.key)
			seg = "[]"
		}
	}
	out := suffix(s.locs(r.slice), seg)
	for _, st := range in.IR.Path {
		for _, g := range pathSegs([]ir.Step{st}) {
			out = suffix(out, g)
		}
	}
	if r.widen {
		out = append(out, s.addrLocs(in, s.locs(in.Args[0]))...)
	}
	return out
}

// symBoxIntoVec is the end of a `vec![..]`: the box that holds the array becomes the Vec.
const symBoxIntoVec = "std::boxed::box_assume_init_into_vec_unsafe"

// boxRoot is the value a box pointer is a copy or a conversion of.
func boxRoot(v *sg.Value) *sg.Value {
	for i := 0; i < 8 && v != nil && v.Instr != nil && (v.Instr.Op == ir.OpCopy || v.Instr.Op == ir.OpConvert) && len(v.Instr.Args) == 1 && v.Instr.Args[0] != nil; i++ {
		v = v.Instr.Args[0]
	}
	return v
}

// vecMacroArray is the array that `vec![a, b]` made in this function and put in the box that the call turns into a Vec (nil when the
// call is no such end): MIR allocates the box, stores the array in its `value`, and makes the Vec of the box.
func (s *state) vecMacroArray(cc *callCtx) *sg.Value {
	if len(cc.in.Args) != 1 || cc.in.Args[0] == nil {
		return nil
	}
	box := boxRoot(cc.in.Args[0])
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || in.IR == nil || in.IR.Field != "value" || len(in.Args) != 2 || in.Args[0] == nil || in.Args[1] == nil {
				continue
			}
			a := throughCopies(in.Args[0])
			if a.Instr == nil || a.Instr.Op != ir.OpAddrOf || len(a.Instr.Args) != 1 || len(a.Instr.IR.Path) != 1 || a.Instr.IR.Path[0].Field != "value" || boxRoot(a.Instr.Args[0]) != box {
				continue
			}
			if arr := in.Args[1]; arr.Instr != nil && arr.Instr.Op == ir.OpAlloc && arr.Class == ir.ClassContainer {
				return arr
			}
		}
	}
	return nil
}

// vecOfKeyedElems applies the end of a `vec![..]` whose elements have the cells of their keys (keyedelem.go): the Vec has the cells of the
// array as they are. The model of the call says that the Vec holds what the box holds, and the cells of the keys are below the box's
// "/value/value/*", where the depth of a path cuts them and a callee that reads the Vec at "[=s:k]/1" does not find them. It is false for
// every other call, which the model applies.
func (s *state) vecOfKeyedElems(cc *callCtx, mref *ModelRef) bool {
	if cc.sym != symBoxIntoVec || !s.hasKeyedElems() || len(cc.roots) != 1 {
		return false
	}
	ke := s.eng.keyedElemsOf()
	if ke == nil {
		return false
	}
	arr := s.vecMacroArray(cc)
	if arr == nil {
		return false
	}
	keyed := false
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpIndexStore && len(in.Args) == 3 && in.Args[0] == arr {
				if _, ok := ke.stores[in]; !ok {
					return false
				}
				keyed = true
			}
		}
	}
	if !keyed {
		return false
	}
	base := s.whyFn(cc.in, "propagated by "+cc.sym)
	s.copyLoc(Loc{own(arr), ""}, Loc{cc.roots[0], ""}, func(f found) *why {
		w := base(f)
		w.setModel(mref)
		return w
	})
	return true
}

// isVecMacroArray says whether the array is the one that `vec![..]` makes: it is only written by index_store, and stored once in the
// `value` of a box.
func isVecMacroArray(arr *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	boxed := 0
	for _, u := range uses[arr] {
		switch {
		case u.Op == ir.OpIndexStore && len(u.Args) == 3 && u.Args[0] == arr:
		case u.Op == ir.OpFieldStore && len(u.Args) == 2 && u.Args[1] == arr && u.IR != nil && u.IR.Field == "value":
			boxed++
		default:
			return false
		}
	}
	return boxed == 1
}

// mutRefTo is the type that a `&mut T` value points to ("" for another type).
func mutRefTo(v *sg.Value) ir.TypeID {
	if v == nil || !strings.HasPrefix(string(v.Type), "&mut ") {
		return ""
	}
	return ir.TypeID(strings.TrimPrefix(string(v.Type), "&mut "))
}

// rustMutRefTypes are the types that the program makes a `&mut` of. A write through one (`first_mut`, `iter_mut`, a function that
// is given it) may not land in the cells of the keys, and a write through a `&mut [T]` lands in them only. So the type is not given
// up: its reads see both (keyedAddrLocs).
func rustMutRefTypes(canon ir.TypeCanon, fns []*sg.Func) map[elemName]bool {
	out := map[elemName]bool{}
	add := func(vs []*sg.Value) {
		for _, v := range vs {
			if t := mutRefTo(v); t != "" {
				out[elemNameOf(canon, t)] = true
			}
		}
	}
	for _, fn := range fns {
		if ir.LangOf(ir.FuncID(fn.ID)) != ir.LangRust {
			continue
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				add(in.Args)
				add(in.Dsts)
			}
		}
	}
	return out
}

// onlyCompared says whether the address v is only given to a comparison (`eq`, `ne`), which does not write what it is given.
func onlyCompared(v *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	for _, u := range uses[v] {
		switch {
		case u.Op == ir.OpCopy && len(u.Dsts) == 1 && onlyCompared(u.Dsts[0], uses):
		case u.Op == ir.OpCall && u.Callee != nil && (u.Callee.Symbol == symPartialEqEq || u.Callee.Symbol == "std::cmp::PartialEq::ne"):
		default:
			return false
		}
	}
	return true
}

// dropRustKeyWrites gives up the types whose key field may be written after the element is made, which would move the element to
// another key (dropKeyWrites for Rust, where a write is a field_store through a `&mut` of the element or a store through the address of the field
// or of the element): the address of the key field of an element that is reached through a `&mut`, which is not only compared, a store of the
// whole element through a `&mut`, and a `mem::swap`, `replace` or `take` of one.
func dropRustKeyWrites(out *keyIndexes, fns []*sg.Func) {
	for _, fn := range fns {
		if len(out.fields) == 0 {
			return
		}
		if ir.LangOf(ir.FuncID(fn.ID)) != ir.LangRust {
			continue
		}
		var uses map[*sg.Value][]*sg.Instr
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				switch in.Op {
				case ir.OpAddrOf:
					if len(in.Args) != 1 || in.IR == nil || len(in.IR.Path) == 0 || in.IR.Path[0].Kind != ir.StepField || len(in.Dsts) != 1 {
						continue
					}
					typ := out.elem(mutRefTo(in.Args[0]))
					if len(out.fields[typ]) == 0 || out.fields[typ][0] != in.IR.Path[0].Field {
						continue
					}
					if uses == nil {
						uses = usesOf(fn)
					}
					if !onlyCompared(in.Dsts[0], uses) {
						dropKeyType(out, typ)
					}
				case ir.OpFieldStore:
					// `e.0 = ..` through the `&mut` that a loop over iter_mut gave
					if len(in.Args) == 2 && in.Args[0] != nil && in.IR != nil {
						typ := out.elem(mutRefTo(throughCopies(in.Args[0])))
						if len(out.fields[typ]) > 0 && out.fields[typ][0] == in.IR.Field {
							dropKeyType(out, typ)
						}
					}
				case ir.OpStore:
					if len(in.Args) == 2 && in.Args[0] != nil {
						dropKeyType(out, out.elem(mutRefTo(throughCopies(in.Args[0]))))
					}
				case ir.OpCall:
					if in.Callee == nil {
						continue
					}
					switch in.Callee.Symbol {
					case "std::mem::swap", "std::mem::replace", "std::mem::take":
						for _, a := range in.Args {
							if a != nil {
								dropKeyType(out, out.elem(mutRefTo(throughCopies(a))))
							}
						}
					}
				}
			}
		}
	}
}
