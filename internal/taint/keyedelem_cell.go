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
func (ke *keyedElems) cellSeg(typ elemName, seg string) string {
	if ke == nil || !ke.fixed[typ] || !isKeySeg(seg) {
		return seg
	}
	return elemKeySegPrefix + strings.TrimPrefix(seg, keySegPrefix)
}

// fixElemKeys finds the Go types whose cells of keys may go with the elements: nothing can write the key field after the
// element is made (the conditions of the tags of kinds, kindtag.go, for the one field). findKeyedElems has given up the types
// that are read at a constant index (append would have made the element "[]", which such a read sees).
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
	keys := map[string]string{} // the struct -> its key field
	for typ, fields := range ke.fields {
		// an elemName is the name that fieldConsts gives the struct (goStructOf)
		t, f := string(typ), fields[0]
		if l.mayTag(t, f) && !c.goAddressed[fieldKey{t, f}] && !c.poisoned[f] {
			keys[t] = f
		}
	}
	dropWrittenKinds(keys, fns, l)
	ke.fixed = map[elemName]bool{}
	for t := range keys {
		ke.fixed[elemName(t)] = true
	}
}
