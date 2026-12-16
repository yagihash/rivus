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
// What it relies on, as keyindex.go does: the key field is not written after the element is made (dropKeyWrites), and a key that is
// not known is "[]". And that nothing reads a constant index of such an element, whose "[k]" cell the cells of the keys do not
// show: a type whose elements are read or addressed by a constant index is given up. A search of the type by another field, or a
// type that two fields tell apart, is given up too. Go only. A key that is a parameter (`find(es, k)`) is the cell of the constant that a caller gives it (Summary.KeyParams, as keyindex.go).

// keyedRead is a read of a field of an element where a branch has decided its key: the slice is the one the element came from.
type keyedRead struct {
	typ   ir.TypeID
	slice *sg.Value
	seg   string
	// key is the parameter that the key is compared with, where seg is "" (a caller's constant gives the cell: funcspec_const.go)
	key *sg.Value
}

type keyedStore struct {
	typ ir.TypeID
	seg string // "[]" where the key is not a constant
}

type keyedElems struct {
	fields map[ir.TypeID][]string // for dropKeyWrites
	reads  map[*sg.Instr]keyedRead
	stores map[*sg.Instr]keyedStore
}

type keyedCand struct {
	typ   ir.TypeID
	field string
	seg   string
	key   *sg.Value // the parameter that the field is compared with, where seg is ""
	elem  *sg.Value // the variable that holds the element
	slice *sg.Value
	to    *sg.Block // where the key is equal
	fn    *sg.Func
}

func isGoFunc(fn *sg.Func) bool { return ir.LangOf(ir.FuncID(fn.ID)) == "go" }

// findKeyedCands finds the branches of fn that compare a field of the element of a slice with a constant.
func findKeyedCands(fn *sg.Func) []keyedCand {
	var out []keyedCand
	var uses map[*sg.Value][]*sg.Instr
	for _, b := range fn.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpBranch || len(t.Args) != 1 || t.Args[0] == nil || t.Args[0].Instr == nil {
			continue
		}
		c := t.Args[0].Instr
		if c.Op != ir.OpBinop || c.IR == nil || c.IR.Operator != "==" || len(c.Args) != 2 || c.Args[0] == nil || c.Args[1] == nil {
			continue
		}
		for side := 0; side < 2; side++ {
			k := throughCopies(c.Args[side])
			seg := constKeySeg(k)
			f := throughCopies(c.Args[1-side])
			if seg == "" && (k.Kind != sg.KParam || k.Func != fn) {
				continue
			}
			if seg != "" {
				k = nil
			}
			if f.Instr == nil || f.Instr.Op != ir.OpFieldLoad || f.Instr.IR == nil || len(f.Instr.Args) != 1 {
				continue
			}
			e := throughCopies(f.Instr.Args[0])
			if e.Instr == nil || (e.Instr.Op != ir.OpAlloc && e.Instr.Op != ir.OpIndexLoad) {
				continue
			}
			if uses == nil {
				uses = usesOf(fn)
			}
			x, _, typ, ok := elemAt(e, uses)
			// the element is a value: an element that is a pointer is read through "[]/*"
			if !ok || typ == "" || strings.HasPrefix(string(typ), "*") || (e.Instr.Op == ir.OpIndexLoad && strings.HasPrefix(string(e.Type), "*")) {
				continue
			}
			var to *sg.Block
			for k, ed := range b.Edges {
				if ed.Kind == ir.EdgeTrue && k < len(b.Succs) {
					to = b.Succs[k]
				}
			}
			if to == nil || len(to.Preds) != 1 {
				continue
			}
			out = append(out, keyedCand{typ, f.Instr.IR.Field, seg, k, e, x, to, fn})
		}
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
func findKeyedElems(fns []*sg.Func, ki *keyIndexes) *keyedElems {
	byType := map[ir.TypeID][]string{}
	reads := map[*sg.Instr]keyedRead{}
	for _, fn := range fns {
		if !isGoFunc(fn) || len(fn.Blocks) == 0 {
			continue
		}
		for _, c := range findKeyedCands(fn) {
			n := 0
			for _, b := range fn.Blocks {
				if !c.to.Dominates(b) {
					continue
				}
				for _, in := range b.Instrs {
					if in.Op != ir.OpFieldLoad || in.IR == nil || in.IR.Field == c.field || len(in.Args) != 1 || in.Args[0] == nil || throughCopies(in.Args[0]) != c.elem {
						continue
					}
					reads[in] = keyedRead{c.typ, c.slice, c.seg, c.key}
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
	out := &keyedElems{fields: map[ir.TypeID][]string{}, reads: reads, stores: map[*sg.Instr]keyedStore{}}
	for t, fs := range byType {
		if len(fs) > 1 || ki != nil && len(ki.fields[t]) > 0 && ki.fields[t][0] != fs[0] {
			continue // two fields (or a search by another one) tell the type apart: two names for one cell
		}
		sort.Strings(fs)
		out.fields[t] = fs
	}
	// the writes of the key field are found by the keyindex's check (a keyIndexes holds only the fields here)
	chk := &keyIndexes{funcs: map[*sg.Func]*keyIndex{}, fields: out.fields}
	dropKeyWrites(chk, fns)
	for _, fn := range fns {
		if len(out.fields) == 0 {
			break
		}
		if !isGoFunc(fn) {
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
					if in.IR.Elem == 0 || len(in.Args) != 3 || in.Args[2] == nil || len(out.fields[in.Args[2].Type]) == 0 {
						continue
					}
					if uses == nil {
						uses = usesOf(fn)
					}
					out.stores[in] = keyedStore{in.Args[2].Type, literalKeySeg(in, out.fields[in.Args[2].Type][0], uses)}
				case ir.OpIndexLoad:
					if in.IR.Elem > 0 && len(in.Dsts) == 1 {
						delete(out.fields, in.Dsts[0].Type)
					}
				case ir.OpAddrOf:
					if len(in.Args) > 0 && in.Args[0] != nil && len(in.IR.Path) > 0 {
						if _, ok := in.IR.Path[0].ElemNumber(); ok {
							delete(out.fields, containerElem(in.Args[0].Type))
						}
					}
				}
			}
		}
	}
	for in, r := range out.reads {
		if len(out.fields[r.typ]) == 0 {
			delete(out.reads, in)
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

// literalKeySeg is the cell of the key of the element that the store puts at a constant index, when the element is a literal
// (a variable that only had its key field stored, once, and was copied here), and "[]" (any key) for any other element.
func literalKeySeg(st *sg.Instr, field string, uses map[*sg.Value][]*sg.Instr) string {
	v := st.Args[2]
	if v.Instr == nil || v.Instr.Op != ir.OpLoad || len(v.Instr.Args) != 1 || v.Instr.Args[0] == nil {
		return "[]"
	}
	lit := v.Instr.Args[0]
	if lit.Instr == nil || lit.Instr.Op != ir.OpAlloc {
		return "[]"
	}
	var key *sg.Value
	for _, u := range uses[lit] {
		switch {
		case u == v.Instr:
		case u.Op == ir.OpFieldStore && len(u.Args) == 2 && u.Args[0] == lit && u.IR != nil:
			if u.IR.Field == field {
				if key != nil || u.Block != v.Instr.Block || u.Index > v.Instr.Index {
					return "[]"
				}
				key = u.Args[1]
			}
		default:
			return "[]"
		}
	}
	if key == nil {
		return "[]"
	}
	if seg := constKeySeg(throughCopies(key)); seg != "" {
		return seg
	}
	return "[]"
}

func (e *Engine) keyedElemsOf() *keyedElems {
	e.keyedOnce.Do(func() { e.keyedEl = findKeyedElems(e.prog.Funcs, e.keyIndexes()) })
	return e.keyedEl
}

// keyedStoreLocs are the cells that a store at a constant index of an element of such a type writes (nil for the other stores).
func (s *state) keyedStoreLocs(in *sg.Instr, base []Loc) []Loc {
	if !s.isGo {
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
	return suffix(base, st.seg)
}

// keyedReadLocs are the cells that a read of a field of an element reads where a branch decided its key (nil for the other reads).
func (s *state) keyedReadLocs(in *sg.Instr) []Loc {
	if !s.isGo {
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
	return suffix(suffix(s.locs(r.slice), seg), in.IR.Field)
}
