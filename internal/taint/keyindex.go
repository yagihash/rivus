package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The elements of a slice that a linear search finds by a key have a cell of their own for each constant key, as the values of a
// map do (mapkeycells.go).
//
//	func (c *Ctx) at(k string) int {                  // the index of the element whose k field is the key
//		for i := 0; i < len(c.slots); i++ { if c.slots[i].k == k { return i } }
//		c.slots = append(c.slots, slot{k: k})        // a new element has the key too
//		return len(c.slots) - 1
//	}
//	func (c *Ctx) Set(k, v string) { i := c.at(k); c.slots[i].v = v }
//
// Without this every element is "[]" (any element) and a read of c.slots[c.at("a")].v finds what was written to
// c.slots[c.at("b")].v (container_element_imprecision). A function is such a search (keyIndex) when its one result is an int and
//   - a comparison of a field of an element X[i] with a parameter p decides a branch, and
//   - every return is the index i on the branch where the two are equal (found), a negative constant (not found), or
//     len(X)-1 after `X = append(X, T{field: p})` (made).
//
// The element is then the one for the key p, and an access `X[f(..p..)]` is an access of the cell of the key at the argument p
// (indexKeySeg): a constant there is a "[=s:..]" cell, as for a map
// ("[=e:s:..]" where the key is fixed: keyedelem_cell.go); a key that is a parameter of the function says so
// (Summary.KeyParams) and a caller with a constant has the function analysed again with it (funcspec_const.go). An append of one
// element that has the key field of such a search puts it in the cell of its key as well (appendKeySeg). The reading and the
// writing of a key that is not known stay "[]", which is every cell of the keys (segCompat).
//
// What it relies on, as the keys of a map do: the key field of an element is not written after the element is made (a write
// would move the element to another key; a store `X[i].k = ..` or a call that gives the address of an element to a callee that may write k, found anywhere in the program,
// gives the cells up: dropKeyWrites), and
// one key is one cell, so two elements with the same key are in one cell (more than the truth, never less). Go only; a search that
// has another shape (a range with an index that is changed, a search by a function value, the element itself as the key) is not one.
//
// Rust has no such search (the rivus-bench row `lookup--constkey`, a `get` and a `set` over a Vec of slots with a comparison
// `slots[i].k == k`, stays as it is): the comparison is a call of `PartialEq::eq` on a reference and the loop is an iterator, which is a
// new analysis and not a model. The loop that reads each element (`for e in es { if e.0 == k { .. } }`) has the cells of keyedelem.go
// (keyedelem_rust.go).

// keyField is a field of the element type of a slice that a search compares with its key.
type keyField struct {
	typ   elemName
	field string
}

// keyIndex says that the result of a function is the index of the element whose key field is the parameter param.
type keyIndex struct {
	param int
	key   keyField
	// the slice the search reads: the field of a parameter (field "": the parameter itself)
	slice sliceRef
}

type sliceRef struct {
	param int
	field string
}

// keyIndexes are the searches of a program and the key fields of their elements.
type keyIndexes struct {
	funcs  map[*sg.Func]*keyIndex
	fields map[elemName][]string // sorted
	canon  ir.TypeCanon          // the aliases of the program (elem)
	boxed  []ir.BoxedWrite       // keyindex_heldaddr.go

	mayWrite      map[mayWriteKeyOf]bool // keyindex_methodwrite.go
	mayWriteWalks int
}

// elem is the name of the element type t in the tables.
func (k *keyIndexes) elem(t ir.TypeID) elemName { return elemNameOf(k.canon, t) }

// elemType is the type of an element without the "*" of a pointer to it.
func elemType(t ir.TypeID) ir.TypeID { return ir.TypeID(strings.TrimPrefix(string(t), "*")) }

// findKeyIndexes finds the searches among the functions (nil for none: most programs have none).
func findKeyIndexes(fns []*sg.Func, canon ir.TypeCanon, boxed []ir.BoxedWrite) *keyIndexes {
	var out *keyIndexes
	for _, fn := range fns {
		ki := keyIndexOf(fn, canon)
		if ki == nil {
			continue
		}
		if out == nil {
			out = &keyIndexes{funcs: map[*sg.Func]*keyIndex{}, fields: map[elemName][]string{}, canon: canon, boxed: boxed}
		}
		out.funcs[fn] = ki
		have := false
		for _, f := range out.fields[ki.key.typ] {
			have = have || f == ki.key.field
		}
		if !have {
			out.fields[ki.key.typ] = append(out.fields[ki.key.typ], ki.key.field)
		}
	}
	if out != nil {
		for t, fs := range out.fields {
			if len(fs) > 1 {
				// the same element searched by two fields has two names for one cell: the cells of its keys are not used
				for fn, ki := range out.funcs {
					if ki.key.typ == t {
						delete(out.funcs, fn)
					}
				}
				delete(out.fields, t)
				continue
			}
			sort.Strings(fs)
		}
		dropKeyWrites(out, fns)
		if len(out.funcs) == 0 {
			return nil
		}
	}
	return out
}

// dropKeyWrites gives up the cells of the keys of an element type whose key field is written after the element is made
// (`X[i].k = ..`: the element moves to another key, which the cell of its old key does not know). A literal `T{k: ..}` is the
// making of an element and is no such write; only a store through the address of an element of a slice is, or a call that hands that address to a callee that may write the
// key field (keyindex_methodwrite.go), or what a held or converted address lets be written unseen (keyindex_heldaddr.go).
func dropKeyWrites(out *keyIndexes, fns []*sg.Func) {
	held := &heldElems{held: map[elemName]bool{}, written: map[elemName]bool{}}
	for _, fn := range fns {
		if len(out.fields) == 0 {
			return
		}
		goFn := ir.LangOf(ir.FuncID(fn.ID)) == ir.LangGo
		var uses map[*sg.Value][]*sg.Instr
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if goFn && (in.Op == ir.OpAddrOf || in.Op == ir.OpFieldStore || in.Op == ir.OpConvert) {
					if uses == nil {
						uses = usesOf(fn)
					}
					held.see(out, in, uses)
				}
				if in.Op == ir.OpCall && len(out.fields) > 0 {
					if uses == nil {
						uses = usesOf(fn)
					}
					if typ, ok := callWritesKey(out, in, uses); ok {
						dropKeyType(out, typ)
					}
					continue
				}
				if in.Op != ir.OpFieldStore || in.IR == nil || len(in.Args) != 2 || in.Args[0] == nil {
					continue
				}
				if a := throughCopies(in.Args[0]); a.Instr == nil || a.Instr.Op != ir.OpAddrOf {
					continue
				}
				if uses == nil {
					uses = usesOf(fn)
				}
				at, ok := elemPlace(in.Args[0], uses)
				if !ok {
					continue
				}
				typ := out.elem(at)
				for _, f := range out.fields[typ] {
					if f != in.IR.Field {
						continue
					}
					dropKeyType(out, typ)
					break
				}
			}
		}
	}
	held.seeBoxedData(out)
	held.drop(out)
}

// dropKeyType gives up the cells of the keys of an element type.
func dropKeyType(out *keyIndexes, typ elemName) {
	for sfn, ki := range out.funcs {
		if ki.key.typ == typ {
			delete(out.funcs, sfn)
		}
	}
	delete(out.fields, typ)
}

// usesOf lists, for each value of the function, the instructions that take it as an operand.
func usesOf(fn *sg.Func) map[*sg.Value][]*sg.Instr {
	uses := map[*sg.Value][]*sg.Instr{}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a != nil {
					uses[a] = append(uses[a], in)
				}
			}
		}
	}
	return uses
}

func isParamOf(v *sg.Value, fn *sg.Func) bool {
	return v != nil && v.Kind == sg.KParam && v.Func == fn
}

// elemAt is the slice and the index of the element a value is: the address of X[i], the copy that an index_load of X[i] gives, or a
// local variable that is made of that copy and nothing else (`for i, f := range X`: f). typ is the type of the value as it is
// (the element, or a pointer to it): elemNameOf makes the name of the element from it.
func elemAt(v *sg.Value, uses map[*sg.Value][]*sg.Instr) (x, idx *sg.Value, typ ir.TypeID, ok bool) {
	v = throughCopies(v)
	in := v.Instr
	if in == nil || v.Index != 0 {
		return nil, nil, "", false
	}
	switch in.Op {
	case ir.OpAddrOf:
		if in.IR == nil || in.IR.Global != "" || len(in.Args) != 2 || len(in.IR.Path) != 1 || in.IR.Path[0].Kind != ir.StepIndex {
			return nil, nil, "", false
		}
		return in.Args[0], in.Args[1], v.Type, true
	case ir.OpIndexLoad:
		if in.IR == nil || in.IR.Keyed || in.IR.CharRead || len(in.Args) != 2 || len(in.Dsts) != 1 || in.Args[1] == nil || in.Args[1].Kind == sg.KConst {
			return nil, nil, "", false
		}
		return in.Args[0], in.Args[1], v.Type, true
	case ir.OpAlloc:
		var from *sg.Value
		for _, u := range uses[v] {
			switch {
			case u.Op == ir.OpStore && len(u.Args) == 2 && u.Args[0] == v:
				if from != nil {
					return nil, nil, "", false
				}
				from = u.Args[1]
			case u.Op == ir.OpFieldLoad && u.Args[0] == v:
			default:
				return nil, nil, "", false
			}
		}
		if from == nil || from.Instr == nil || from.Instr.Op != ir.OpIndexLoad {
			return nil, nil, "", false
		}
		x, idx, _, ok = elemAt(from, uses)
		return x, idx, v.Type, ok
	}
	return nil, nil, "", false
}

// elemPlace is the type of the element that a write through v goes to, as the type of v says it: what elemAt knows, and the
// address of an element at a constant index (`X[0]`), which has no index value to be the one of a search.
func elemPlace(v *sg.Value, uses map[*sg.Value][]*sg.Instr) (ir.TypeID, bool) {
	if _, _, at, ok := elemAt(v, uses); ok {
		return at, true
	}
	v = throughCopies(v)
	in := v.Instr
	if in == nil || v.Index != 0 || in.Op != ir.OpAddrOf || in.IR == nil || in.IR.Global != "" || len(in.Args) != 1 || len(in.IR.Path) != 1 || in.IR.Path[0].Kind != ir.StepIndex {
		return "", false
	}
	return v.Type, true
}

// keyIndexOf is the search that fn is, or nil.
func keyIndexOf(fn *sg.Func, canon ir.TypeCanon) *keyIndex {
	if fn.IR == nil || len(fn.IR.Results) != 1 || fn.IR.Results[0] != "int" || len(fn.Blocks) == 0 || ir.LangOf(ir.FuncID(fn.ID)) != "go" {
		return nil
	}
	uses := usesOf(fn)
	var (
		found    *keyIndex
		xv, idx  *sg.Value
		yes      *sg.Block // where the key is equal
		compared int
	)
	for _, b := range fn.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpBranch || len(t.Args) != 1 || t.Args[0] == nil || t.Args[0].Instr == nil {
			continue
		}
		c := t.Args[0].Instr
		if c.Op != ir.OpBinop || c.IR == nil || c.IR.Operator != "==" || len(c.Args) != 2 {
			continue
		}
		for side := 0; side < 2; side++ {
			p, f := throughCopies(c.Args[side]), throughCopies(c.Args[1-side])
			if !isParamOf(p, fn) || f.Instr == nil || f.Instr.Op != ir.OpFieldLoad || f.Instr.IR == nil {
				continue
			}
			x, i, typ, ok := elemAt(f.Instr.Args[0], uses)
			if !ok || typ == "" {
				continue
			}
			var to *sg.Block
			for k, e := range b.Edges {
				if e.Kind == ir.EdgeTrue && k < len(b.Succs) {
					to = b.Succs[k]
				}
			}
			if to == nil || len(to.Preds) != 1 {
				continue
			}
			compared++
			found = &keyIndex{param: p.Param, key: keyField{elemNameOf(canon, typ), f.Instr.IR.Field}}
			xv, idx, yes = x, i, to
		}
	}
	if compared != 1 {
		return nil
	}
	{
		x := throughCopies(xv)
		switch {
		case isParamOf(x, fn):
			found.slice = sliceRef{x.Param, ""}
		case x.Instr != nil && x.Instr.Op == ir.OpFieldLoad && x.Instr.IR != nil && isParamOf(throughCopies(x.Instr.Args[0]), fn):
			found.slice = sliceRef{throughCopies(x.Instr.Args[0]).Param, x.Instr.IR.Field}
		default:
			return nil
		}
	}
	nFound := 0
	for _, b := range fn.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpReturn {
			continue
		}
		if len(t.Args) != 1 || t.Args[0] == nil {
			return nil
		}
		r := throughCopies(t.Args[0])
		switch {
		case r == throughCopies(idx) && yes.Dominates(b):
			nFound++
		case r.Kind == sg.KConst && r.Const != nil && r.Const.Kind == ir.ConstInt && strings.HasPrefix(r.Const.Value, "-"):
		case madeIndex(fn, r, xv, found, canon, uses):
		default:
			return nil
		}
	}
	if nFound == 0 {
		return nil
	}
	return found
}

// madeIndex says that r is len(X)-1 of the slice X (a field of a parameter) that this function appends an element that has the
// key to.
func madeIndex(fn *sg.Func, r, x *sg.Value, ki *keyIndex, canon ir.TypeCanon, uses map[*sg.Value][]*sg.Instr) bool {
	x = throughCopies(x)
	if x.Instr == nil || x.Instr.Op != ir.OpFieldLoad || x.Instr.IR == nil || !isParamOf(throughCopies(x.Instr.Args[0]), fn) {
		return false
	}
	if r.Instr == nil || r.Instr.Op != ir.OpBinop || r.Instr.IR == nil || r.Instr.IR.Operator != "-" || len(r.Instr.Args) != 2 {
		return false
	}
	one, ln := r.Instr.Args[1], r.Instr.Args[0]
	if one.Kind != sg.KConst || one.Const == nil || one.Const.Value != "1" || ln == nil || ln.Instr == nil || !isCall(ln.Instr, "builtin.len") || len(ln.Instr.Args) != 1 {
		return false
	}
	y := throughCopies(ln.Instr.Args[0])
	if y.Instr == nil || y.Instr.Op != ir.OpFieldLoad || y.Instr.IR == nil || y.Instr.IR.Field != x.Instr.IR.Field || throughCopies(y.Instr.Args[0]) != throughCopies(x.Instr.Args[0]) {
		return false
	}
	// a store of the field of the same object that holds the result of an append of an element with the key
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || in.IR == nil || in.IR.Field != x.Instr.IR.Field || len(in.Args) != 2 || throughCopies(in.Args[0]) != throughCopies(x.Instr.Args[0]) {
				continue
			}
			ap := in.Args[1]
			if ap == nil || ap.Instr == nil || !isCall(ap.Instr, "builtin.append") {
				continue
			}
			if k := appendKey(ap.Instr, canon, ki.key.typ, ki.key.field, uses); k != nil && throughCopies(k) == fn.Params[ki.param] {
				return true
			}
		}
	}
	return false
}

// appendKey is the key of the one element that the call `append(X, T{field: key, ...})` adds, for the key field of T (a type with cells
// of keys has one), and nil where it is another call, more than one element or no such literal.
func appendKey(call *sg.Instr, canon ir.TypeCanon, typ elemName, field string, uses map[*sg.Value][]*sg.Instr) *sg.Value {
	if len(call.Args) != 2 || call.Args[1] == nil {
		return nil
	}
	va := throughCopies(call.Args[1])
	if va.Instr == nil || va.Instr.Op != ir.OpAlloc || !strings.HasPrefix(string(elemType(va.Type)), "[1]") {
		return nil
	}
	var store *sg.Instr
	for _, u := range uses[va] {
		if u.Op != ir.OpIndexStore {
			continue
		}
		if store != nil || len(u.Args) != 3 || u.IR == nil || u.IR.Elem != 1 || u.Args[2] == nil {
			return nil
		}
		store = u
	}
	if store == nil {
		return nil
	}
	elem := store.Args[2]
	if elem.Instr == nil || elem.Instr.Op != ir.OpLoad || len(elem.Instr.Args) != 1 {
		return nil
	}
	lit := elem.Instr.Args[0]
	if lit == nil || lit.Instr == nil || lit.Instr.Op != ir.OpAlloc || elemNameOf(canon, lit.Type) != typ {
		return nil
	}
	return literalKey(store, field, uses)
}

// indexKeySeg is the cell of the key that the address of an element names, when its index is what a search gives for a key: the
// cell of the constant key, and "" (any element) when the key is not a constant (a parameter of this function is noted in Go, not in Dart: noteMapKeyParam).
func (s *state) indexKeySeg(in *sg.Instr) string {
	ki := s.eng.keyIndexes()
	if ki == nil || !s.isGo || len(in.Args) != 2 || len(in.Dsts) != 1 || in.Args[1] == nil {
		return ""
	}
	idx := in.Args[1]
	if idx.Instr == nil || idx.Instr.Op != ir.OpCall || idx.Index != 0 || idx.Instr.Static == nil {
		return ""
	}
	call := idx.Instr
	info := ki.funcs[call.Static]
	if info == nil {
		return ""
	}
	args := s.callOf(call).paramValues(call.Static, nil)
	if info.param >= len(args) || args[info.param] == nil || ki.elem(in.Dsts[0].Type) != info.key.typ {
		return ""
	}
	// the slice that is indexed is the one the search read: the same field of the same argument
	x := throughCopies(in.Args[0])
	if info.slice.param >= len(args) || args[info.slice.param] == nil {
		return ""
	}
	base := throughCopies(args[info.slice.param])
	if info.slice.field == "" {
		if x != base {
			return ""
		}
	} else if x.Instr == nil || x.Instr.Op != ir.OpFieldLoad || x.Instr.IR == nil || x.Instr.IR.Field != info.slice.field || throughCopies(x.Instr.Args[0]) != base {
		return ""
	}
	key := args[info.param]
	seg := s.keySegOf(key)
	if seg == "" {
		s.noteMapKeyParam(key)
	}
	return s.eng.keyedElemsOf().cellSeg(info.key.typ, seg)
}

// appendKeySeg is the cell of the key of the element that an append adds (see appendKey), "" for any element.
func (s *state) appendKeySeg(in *sg.Instr) string {
	ki, ke := s.eng.keyIndexes(), s.eng.keyedElemsOf()
	if (ki == nil && ke == nil) || !s.isGo || len(in.Args) != 2 || in.Args[1] == nil {
		return ""
	}
	va := throughCopies(in.Args[1])
	if va.Instr == nil || va.Instr.Op != ir.OpAlloc {
		return ""
	}
	// the element type is the one of the literal: only the types that have a key field cost the scan of the function
	canon := s.eng.elemCanon()
	typ := elemNameOf(canon, ir.TypeID(strings.TrimPrefix(string(elemNameOf(canon, va.Type)), "[1]")))
	var fields []string
	if ki != nil {
		fields = ki.fields[typ]
	}
	if ke != nil && len(fields) == 0 {
		fields = ke.fields[typ] // the fields that a branch decides by a constant (keyedelem.go)
	}
	if len(fields) == 0 {
		return ""
	}
	if s.fnUses == nil {
		s.fnUses = usesOf(s.fn)
	}
	key := appendKey(in, canon, typ, fields[0], s.fnUses)
	if key == nil {
		return ""
	}
	seg := s.keySegOf(key)
	if seg == "" {
		s.noteMapKeyParam(key)
	}
	return ke.cellSeg(typ, seg)
}

// keyIndexes are the searches of the program, found once.
func (e *Engine) keyIndexes() *keyIndexes {
	e.keyIdxOnce.Do(func() { e.keyIdx = findKeyIndexes(e.prog.Funcs, e.elemCanon(), e.prog.IR.BoxedWrites) })
	return e.keyIdx
}

// withKeyCell is rel (the path of an element that append copies, below the elements of its second argument) with its first element
// segment the cell of the key.
func withKeyCell(rel, seg string) string {
	for i := 0; i < len(rel); {
		s, end := segAt(rel, i)
		if s == "[]" || isIdxSeg(s) {
			return rel[:i] + "/" + seg + rel[end:]
		}
		i = end
	}
	return rel
}
