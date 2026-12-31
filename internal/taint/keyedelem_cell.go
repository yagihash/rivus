package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The cell of the key of an element (keyedelem.go, keyindex.go) is written as the cell of a constant key of a map, "[=s:a]". A
// map's key names a place, which a copy to another slice does not keep (movedIdx); an element's key says which element the value
// below it is, so where no write can change it the cell is written "[=e:s:a]" and goes with the element. It is still a cell
// (isKeySeg): a read of "[]" sees it. Where the key may be written after the element is made, the map's form stays, and append
// makes it any element.

// elemKeySegPrefix starts the segment of the cell of an element whose key is fixed.
const elemKeySegPrefix = keySegPrefix + "e:"

// isElemKeySeg reports whether the segment is the cell of an element whose key is fixed.
func isElemKeySeg(seg string) bool { return strings.HasPrefix(seg, elemKeySegPrefix) }

// cellSeg is the segment of the cell of the elements of the type that have the key whose segment is seg ("" and "[]", a key that
// is not known, are as given).
func (ke *keyedElems) cellSeg(typ ir.TypeID, seg string) string {
	if ke == nil || !ke.fixed[typ] || !isKeySeg(seg) {
		return seg
	}
	return elemKeySegPrefix + strings.TrimPrefix(seg, keySegPrefix)
}

// fixElemKeys finds the Go types whose cells of keys may go with the elements: nothing can write the key field after the
// element is made (the conditions of the tags of kinds, kindtag.go, for the one field), and no element is read at a constant
// index under any name of the struct (append would have made it "[]", which such a read sees).
func (e *Engine) fixElemKeys(ke *keyedElems) {
	if ke == nil {
		return
	}
	var fns []*sg.Func
	for _, fn := range e.prog.Funcs {
		if ir.LangOf(ir.FuncID(fn.ID)) == ir.LangGo && len(fn.Blocks) > 0 {
			fns = append(fns, fn)
		}
	}
	if len(fns) == 0 {
		return
	}
	c := e.fieldConsts()
	l := goKinds(c)
	keys := map[string]string{}       // the struct -> its key field
	elems := map[string][]ir.TypeID{} // the struct -> the element types that name it
	open := map[string]bool{}         // the structs whose key may be written, or that have two
	for typ, fields := range ke.fields {
		t := baseType(e.prog.IR.CanonType().Canon(string(typ))) // the name that fieldConsts gives the struct (goStructOf)
		f := fields[0]
		prev, named := keys[t] // another name of the struct (an alias)
		if named && prev != f || !l.mayTag(t, f) || c.goAddressed[fieldKey{t, f}] || c.poisoned[f] {
			open[t] = true
		}
		keys[t] = f
		elems[t] = append(elems[t], typ)
	}
	// findKeyedElems gives up the name that is read at a constant index; the other names of the struct (aliases) are here
	for _, fn := range fns {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if typ, ok := constIndexElem(fn, in); ok {
					open[baseType(e.prog.IR.CanonType().Canon(string(typ)))] = true
				}
			}
		}
	}
	for t := range open {
		delete(keys, t)
	}
	dropWrittenKinds(keys, fns, l)
	ke.fixed = map[ir.TypeID]bool{}
	for t := range keys {
		for _, typ := range elems[t] {
			ke.fixed[typ] = true
		}
	}
}
