package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The elements of a slice that a branch tells apart by a constant in one of their fields have a cell for each constant, as the values
// of a map do (mapkeycells.go) and as the elements that a search finds do (keyindex.go):
//
//	es := []ent{{"a", src()}, {"b", "x"}}     // the element of the key "a" is written to es[=s:a]
//	for _, e := range es {
//		if e.key == "a" { out = e.v }         // e.v is read from es[=s:a].v where the branch holds
//	}
//
// Without this every element is "[0]" or "[1]" (a range reads any of them: "[]"), and the read under `key == "b"` finds what was
// written to the element of "a" (container_element_imprecision). The key field of a type is the field that a comparison with a
// constant (the `==` of an `if` or a `case`) decides a branch by, where the element that is compared (a variable that only holds
// the copy that `range` or an index gave) is read in the branch (findKeyedElems). Where it is applied:
//   - a store of a literal at a constant index (`[]ent{{"a", ..}}`) whose key field is a constant goes to the cell of the key; any
//     other store at a constant index goes to "[]" (any key), which every read of a key sees;
//   - a read of a field of that variable where the branch holds reads the cell of the key (keyedRead).
//
// Where the key field is fixed when the element is made, the cell is written "[=e:s:a]", which goes with the element through
// append (keyedelem_cell.go).
//
// A read may be moved to the cell of a key only where every write of the element lands in the cells: a write that stays
// elsewhere would be lost without a note. Where that is not known, the read is left as it is (findKeyedCands), the type is given
// up (findKeyedElems, dropKeyWrites, dropRustKeyWrites) or the read is widened (rustMutRefTypes). The types are told apart by
// their names behind the aliases (elemName).
//
// What it relies on, as keyindex.go does: the key field is not written after the element is made (dropKeyWrites), and a key that is
// not known is "[]". And that nothing reads a constant index of such an element, whose "[k]" cell the cells of the keys do not
// show: a type whose elements are read or addressed by a constant index is given up. A search of the type by another field, or a
// type that two fields tell apart, is given up too. Go, Rust (keyedelem_rust.go: a Vec of tuples that a `for` reads) and Dart for the records of a list that a `for` reads (iter.next: the key is a
// positional field `$1`, which a record never has written; the types of Dart's values do not tell a record from another, so they are one type
// here, and a read of an element at a constant index of a value that is not a class instance gives it up for the whole program). A key that is a parameter (`find(es, k)`) is the cell of the constant that a caller gives it (Summary.KeyParams, as keyindex.go).

// keyedRead is a read of a field of an element where a branch has decided its key: the slice is the one the element came from.
type keyedRead struct {
	typ   elemName
	slice *sg.Value
	seg   string
	// key is the parameter that the key is compared with, where seg is "" (a caller's constant gives the cell: funcspec_const.go)
	key *sg.Value
	// ptr: the elements are objects (Dart's records), so the fields are below the "*" of the cell of the key
	ptr bool
	// widen: a write of the element may not land in the cells (Rust: rustMutRefTypes), so the read sees more than the cell of its key
	widen bool
}

type keyedStore struct {
	typ elemName
	seg string // "[]" where the key is not a constant
}

type keyedElems struct {
	fields map[elemName][]string // for dropKeyWrites
	reads  map[*sg.Instr]keyedRead
	stores map[*sg.Instr]keyedStore
	// fixed are the types whose key field is written only where the element is made (keyedelem_cell.go)
	fixed map[elemName]bool
}

type keyedCand struct {
	typ   elemName
	field string
	seg   string
	key   *sg.Value // the parameter that the field is compared with, where seg is ""
	elem  *sg.Value // the variable that holds the element
	slice *sg.Value
	to    *sg.Block // where the key is equal
	fn    *sg.Func
	ptr   bool // the element is read through a pointer: a store of it goes to "<cell>/*" (Dart's record is not pointer-like in the IR we have)
}

// hasKeyedElems says whether the function has the cells of keyed elements: Go's, Dart's for the elements that are records, and Rust's (keyedelem_rust.go).
func hasKeyedElems(fn *sg.Func) bool {
	return ir.LangOf(ir.FuncID(fn.ID)) == ir.LangGo || ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart || ir.LangOf(ir.FuncID(fn.ID)) == ir.LangRust
}

// isRecordField says whether the field is a positional field of a Dart record (`$1`): a record cannot be written after it is made,
// so the key field of an element that is one is never written (dropKeyWrites has nothing to look for in Dart).
func isRecordField(f string) bool {
	if len(f) < 2 || f[0] != '$' {
		return false
	}
	for _, c := range f[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// dartRecordType is the one type that the elements of Dart's lists have here: the values of Dart have no type that tells a record
// from another (an alloc is "dynamic", what a loop reads has none). That is sound: a read narrows only where its branch holds the
// same field equal to the constant, and a write that is not a literal with a constant key goes to "[]", which every read sees. What
// is not sound for one record type is given up for all of them (a read of an element at a constant index, a second key field).
const dartRecordType elemName = "dart:record"

// elemTypeOf is the type of an element that is stored, or read at a constant index, in the function fn, and "" for an element that
// has none of the keyed types: a Dart value that is an instance of a class (its type is the ID of the class, which has a '#'; a
// record's alloc is "dynamic" and the elements of a loop have none).
func elemTypeOf(canon ir.TypeCanon, fn *sg.Func, v *sg.Value) elemName {
	if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart {
		if strings.Contains(string(v.Type), "#") && !mayHoldRecord(v.Type) {
			return ""
		}
		return dartRecordType
	}
	if strings.HasPrefix(canon.Canon(string(v.Type)), "*") {
		return "" // the element is a pointer: it is read through "[]/*" and has no cells of keys
	}
	return elemNameOf(canon, v.Type)
}

// mayHoldRecord says whether a Dart static type that is a class can still be a record at run time: Object, Record (and their nullable
// forms) are the supertypes of every record, so `(es[0] as (String, String))` of a `List<Object>` reads a record.
func mayHoldRecord(t ir.TypeID) bool {
	switch strings.TrimSuffix(string(t), "?") {
	case "dart:core#Object", "dart:core#Record":
		return true
	}
	return false
}

// dartIterElem is the slice that the value is an element of, when the value is what `for (final e in X)` reads (the third result of
// iter.next of the iterator that iter.start made of X).
func dartIterElem(v *sg.Value) (*sg.Value, bool) {
	if v.Instr == nil || v.Index != 2 || v.Instr.Op != ir.OpCall || v.Instr.Callee == nil || v.Instr.Callee.Symbol != symRangeNext || len(v.Instr.Args) != 1 || v.Instr.Args[0] == nil {
		return nil, false
	}
	return v.Instr.Args[0], true
}

// findKeyedCands finds the branches of fn that compare a field of the element of a slice with a constant.
func findKeyedCands(canon ir.TypeCanon, fn *sg.Func) []keyedCand {
	var out []keyedCand
	var uses map[*sg.Value][]*sg.Instr
	for _, b := range fn.Blocks {
		load, k, ok := comparedField(b, func(v *sg.Value) bool {
			return constKeySeg(v) != "" || v.Kind == sg.KParam && v.Func == fn
		})
		if !ok {
			continue
		}
		seg := constKeySeg(k)
		if seg != "" {
			k = nil
		}
		e := throughCopies(load.Args[0])
		var (
			x   *sg.Value
			typ elemName
			ptr bool
		)
		if dx, isDart := dartIterElem(e); isDart {
			// Dart: the element is the record that the loop reads; the key is a positional field, which is never written.
			if ir.LangOf(ir.FuncID(fn.ID)) != ir.LangDart || !isRecordField(load.IR.Field) {
				continue
			}
			x, typ, ptr = dx, dartRecordType, pointerLike(e)
		} else {
			// Dart has the cells for what a loop reads only. No store is in a cell of a key under the type of an element that
			// an index reads (`t[i]`): elemTypeOf keys an instance of a class not at all, and a record under dartRecordType.
			if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart || e.Instr == nil || (e.Instr.Op != ir.OpAlloc && e.Instr.Op != ir.OpIndexLoad) {
				continue
			}
			if uses == nil {
				uses = usesOf(fn)
			}
			var ok bool
			var at ir.TypeID
			x, _, at, ok = elemAt(e, uses)
			typ = elemNameOf(canon, at)
			// the element is a value: an element that is a pointer is read through "[]/*"
			if !ok || typ == "" || strings.HasPrefix(string(typ), "*") || (e.Instr.Op == ir.OpIndexLoad && pointerLike(e)) {
				continue
			}
		}
		to := trueArm(b)
		if to == nil {
			continue
		}
		out = append(out, keyedCand{typ, load.IR.Field, seg, k, e, x, to, fn, ptr})
	}
	return out
}

// containerElem is the type of the elements of a slice or an array type (or a pointer to an array).
func containerElem(t ir.TypeID) ir.TypeID {
	s := strings.TrimPrefix(string(t), "*")
	if strings.HasPrefix(s, "[]") {
		return ir.TypeID(s[2:])
	}
	if strings.HasPrefix(s, "[") {
		if i := strings.IndexByte(s, ']'); i > 0 {
			return ir.TypeID(s[i+1:])
		}
	}
	return ""
}

// findKeyedElems finds the types whose elements have cells of keys (nil for none: most programs have none).
func findKeyedElems(fns []*sg.Func, ki *keyIndexes, canon ir.TypeCanon, boxed []ir.BoxedWrite) *keyedElems {
	byType := map[elemName][]string{}
	reads := map[*sg.Instr]keyedRead{}
	for _, fn := range fns {
		if !hasKeyedElems(fn) || len(fn.Blocks) == 0 {
			continue
		}
		cands := func(fn *sg.Func) []keyedCand { return findKeyedCands(canon, fn) }
		if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangRust {
			cands = func(fn *sg.Func) []keyedCand { return findRustKeyedCands(canon, fn) }
		}
		for _, c := range cands(fn) {
			n := 0
			for _, b := range fn.Blocks {
				if !c.to.Dominates(b) {
					continue
				}
				for _, in := range b.Instrs {
					if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangRust {
						if rustFieldRead(in, c.elem, c.field) {
							reads[in] = keyedRead{typ: c.typ, slice: c.slice, seg: c.seg, key: c.key, ptr: c.ptr}
							n++
						}
						continue
					}
					if in.Op != ir.OpFieldLoad || in.IR == nil || in.IR.Field == c.field || len(in.Args) != 1 || in.Args[0] == nil || throughCopies(in.Args[0]) != c.elem {
						continue
					}
					reads[in] = keyedRead{typ: c.typ, slice: c.slice, seg: c.seg, key: c.key, ptr: c.ptr}
					n++
				}
			}
			if n == 0 {
				continue
			}
			have := false
			for _, f := range byType[c.typ] {
				have = have || f == c.field
			}
			if !have {
				byType[c.typ] = append(byType[c.typ], c.field)
			}
		}
	}
	if len(byType) == 0 {
		return nil
	}
	out := &keyedElems{fields: map[elemName][]string{}, reads: reads, stores: map[*sg.Instr]keyedStore{}}
	for t, fs := range byType {
		if len(fs) > 1 || ki != nil && len(ki.fields[t]) > 0 && ki.fields[t][0] != fs[0] {
			continue // two fields (or a search by another one) tell the type apart: two names for one cell
		}
		sort.Strings(fs)
		out.fields[t] = fs
	}
	// the writes of the key field are found by the keyindex's check (a keyIndexes holds only the fields here)
	chk := &keyIndexes{funcs: map[*sg.Func]*keyIndex{}, fields: out.fields, canon: canon, boxed: boxed}
	dropKeyWrites(chk, fns)
	dropRustKeyWrites(chk, fns)
	for _, fn := range fns {
		if len(out.fields) == 0 {
			break
		}
		if !hasKeyedElems(fn) {
			continue
		}
		var uses map[*sg.Value][]*sg.Instr
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.IR == nil || in.IR.Keyed {
					continue
				}
				switch in.Op {
				case ir.OpIndexStore:
					if in.IR.Elem == 0 || len(in.Args) != 3 || in.Args[2] == nil {
						continue
					}
					typ := elemTypeOf(canon, fn, in.Args[2])
					if typ == "" || len(out.fields[typ]) == 0 {
						continue
					}
					if uses == nil {
						uses = usesOf(fn)
					}
					if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangRust && !isVecMacroArray(in.Args[0], uses) {
						// an array of Rust that is read by its constant indexes (`HashMap::from([..])`, an array that is passed on) has
						// the cells of its indexes, not of its keys: the type is given up, as when a constant index is read
						delete(out.fields, typ)
						continue
					}
					out.stores[in] = keyedStore{typ, literalKeySeg(in, out.fields[typ][0], uses)}
				case ir.OpIndexLoad, ir.OpAddrOf:
					if typ, ok := constIndexElem(canon, fn, in); ok {
						delete(out.fields, typ)
					}
				}
			}
		}
	}
	mutable := rustMutRefTypes(canon, fns)
	for in, r := range out.reads {
		switch {
		case len(out.fields[r.typ]) == 0:
			delete(out.reads, in)
		case mutable[r.typ]:
			r.widen = true
			out.reads[in] = r
		}
	}
	for in, s := range out.stores {
		if len(out.fields[s.typ]) == 0 {
			delete(out.stores, in)
		}
	}
	if len(out.fields) == 0 {
		return nil
	}
	return out
}

// constIndexElem is the type of the element that the instruction reads or addresses at a constant index, which does not see the
// cells of the keys (segCompat).
func constIndexElem(canon ir.TypeCanon, fn *sg.Func, in *sg.Instr) (elemName, bool) {
	if in.IR == nil || len(in.Dsts) != 1 {
		return "", false
	}
	switch in.Op {
	case ir.OpIndexLoad:
		if in.IR.Elem > 0 && !in.IR.Keyed {
			return elemTypeOf(canon, fn, in.Dsts[0]), true
		}
	case ir.OpAddrOf:
		if len(in.IR.Path) > 0 {
			if _, ok := in.IR.Path[0].ElemNumber(); ok {
				// the type of the element from the address (`*E`): the name of a named slice or array does not say it
				return elemNameOf(canon, in.Dsts[0].Type), true
			}
		}
	}
	return "", false
}

// literalKeySeg is the cell of the key of the element that the store puts at a constant index, when the element is a literal
// with a constant key (literalKey), and "[]" (any key) for any other element.
func literalKeySeg(st *sg.Instr, field string, uses map[*sg.Value][]*sg.Instr) string {
	if key := literalKey(st, field, uses); key != nil {
		if seg := constKeySeg(throughCopies(key)); seg != "" {
			return seg
		}
	}
	return "[]"
}

// literalKey is the value of the key field of the element that the store puts in an array, when the element is a literal (a
// variable that only had its key field stored, once, and was copied here), and nil where another write may have given the
// element its key.
func literalKey(st *sg.Instr, field string, uses map[*sg.Value][]*sg.Instr) *sg.Value {
	v := st.Args[2]
	// the element made where it is stored: Go copies it from a variable (a load of the alloc), Dart's record is the alloc itself
	lit, at := v, st
	if v.Instr != nil && v.Instr.Op == ir.OpLoad && len(v.Instr.Args) == 1 && v.Instr.Args[0] != nil {
		lit, at = v.Instr.Args[0], v.Instr
	}
	if lit.Instr == nil || lit.Instr.Op != ir.OpAlloc {
		return nil
	}
	var key *sg.Value
	for _, u := range uses[lit] {
		switch {
		case u == at:
		case u.Op == ir.OpFieldStore && len(u.Args) == 2 && u.Args[0] == lit && u.IR != nil:
			if u.IR.Field == field {
				if key != nil || !keyStoreBefore(u, at) {
					return nil
				}
				key = u.Args[1]
			}
		default:
			return nil
		}
	}
	return key
}

func (e *Engine) keyedElemsOf() *keyedElems {
	e.keyedOnce.Do(func() {
		e.keyedEl = findKeyedElems(e.prog.Funcs, e.keyIndexes(), e.elemCanon(), e.prog.IR.BoxedWrites)
		e.fixElemKeys(e.keyedEl)
	})
	return e.keyedEl
}

// keyedStoreLocs are the cells that a store at a constant index of an element of such a type writes (nil for the other stores).
func (s *state) keyedStoreLocs(in *sg.Instr, base []Loc) []Loc {
	if !s.hasKeyedElems() {
		return nil
	}
	ke := s.eng.keyedElemsOf()
	if ke == nil {
		return nil
	}
	st, ok := ke.stores[in]
	if !ok {
		return nil
	}
	return suffix(base, ke.cellSeg(st.typ, st.seg))
}

// keyedReadLocs are the cells that a read of a field of an element reads where a branch decided its key (nil for the other reads).
func (s *state) keyedReadLocs(in *sg.Instr) []Loc {
	if !s.hasKeyedElems() {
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
	if r.key != nil {
		// the key is a parameter: the constant a caller gave it, or any key (the read of every cell) when there is none
		if seg = s.keySegOf(r.key); seg == "" {
			s.noteKeyParam(r.key)
			return nil
		}
	}
	cells := suffix(s.locs(r.slice), ke.cellSeg(r.typ, seg))
	if r.ptr {
		cells = suffix(cells, "*")
	}
	return suffix(cells, in.IR.Field)
}

// hasKeyedElems says whether the cells of keyed elements apply to this function (Go's, Dart's records, and Rust's: keyedelem_rust.go).
func (s *state) hasKeyedElems() bool {
	return s.isGo || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangRust
}

// keyStoreBefore says whether the store u of the key field is made before the element is stored at `at`: before it in the same block, or
// in a block that dominates it (a later field of the literal that branches, as `ok: a && b`; Rust stores the element of `vec![..]` after
// the allocation of the box in another block). A store on one branch only does not dominate.
func keyStoreBefore(u, at *sg.Instr) bool {
	if u.Block == at.Block {
		return u.Index < at.Index
	}
	return u.Block.Dominates(at.Block)
}
