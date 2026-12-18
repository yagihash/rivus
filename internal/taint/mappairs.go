package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A map made of an array literal of pairs whose keys are constants (Rust's `BTreeMap::from([("a", x), ("b", y)])`, `HashMap::from_iter`
// and `[..].into_iter().collect()`) holds what the pair i carries as `insert` would: the value in the cell of the key of the pair
// (mapkeycells.go), so a lookup by "b" does not read what was put under "a". A pair whose key is not a constant, an array that is not
// a literal here and a path that does not name the key or the value of the pair whole keep the flow of mapMadeOfPairs: the pair is
// in the whole map, with the note.

// pairKeyCells says, for the pair at "[i]" of the literal array, the cell of the constant key of the pair ("" for the one that has no
// constant key).
type pairKeyCells struct {
	cells map[string]string
	// viaIter: the array was turned into an iterator first, and the model of that hands what the elements carry to the root of the
	// iterator too, where it has lost the element it came from: the copy at the element's cell is the one that is kept
	viaIter bool
}

// literalPairKeys reads the keys of the array literal that a call makes a map of: the array itself (`From::from`, `from_iter`), or
// the iterator that `into_iter` or `iter` made of it (`collect`). It returns nil where the argument is not such a literal.
func literalPairKeys(arg *sg.Value, blocks []*sg.Block) *pairKeyCells {
	v := throughCopies(arg)
	viaIter := false
	if v != nil && v.Instr != nil && v.Instr.Op == ir.OpCall && v.Instr.Callee != nil && len(v.Instr.Args) == 1 {
		switch v.Instr.Callee.Symbol {
		case "std::iter::IntoIterator::into_iter", "std::slice::iter":
			v = throughCopies(v.Instr.Args[0])
			viaIter = true
		}
	}
	if v == nil || v.Instr == nil || v.Instr.Op != ir.OpAlloc || !strings.HasPrefix(string(v.Type), "[(") {
		return nil
	}
	// the stores of the literal: the pair that each index holds, and the key that the pair's field 0 was given
	pairs := map[string]*sg.Value{}
	keys := map[*sg.Value]string{}
	for _, b := range blocks {
		for _, in := range b.Instrs {
			switch {
			case in.Op == ir.OpIndexStore && len(in.Args) == 3 && in.Args[0] == v && in.IR != nil && in.IR.Elem > 0 && in.Args[2] != nil:
				seg := idxSeg(in.IR.Elem - 1)
				if _, dup := pairs[seg]; dup {
					return nil
				}
				pairs[seg] = throughCopies(in.Args[2])
			case in.Op == ir.OpFieldStore && len(in.Args) == 2 && in.IR != nil && in.IR.Field == "0" && in.Args[0] != nil && in.Args[1] != nil:
				// a store that is not a constant counts too: a pair whose key was written twice (a constant and then another value, or
				// the reverse) is not told apart, so the value stays in the whole map
				seg := constKeySeg(throughCopies(in.Args[1]))
				pair := throughCopies(in.Args[0])
				if _, dup := keys[pair]; dup {
					keys[pair] = ""
				} else {
					keys[pair] = seg
				}
			}
		}
	}
	out := &pairKeyCells{cells: map[string]string{}, viaIter: viaIter}
	for seg, p := range pairs {
		out.cells[seg] = keys[p]
	}
	return out
}

// atIteratorRoot says that the flow was found at the root of the iterator that the literal was turned into: what it carries is also
// at the cell of its element, which says the key, so it is not written again as the whole pair's.
func (k *pairKeyCells) atIteratorRoot(path string) bool { return k.viaIter && path == "" }

// cellOf is where the flow that was found at the path of the array goes in the map: the cell of the pair's constant key for the value
// (isKey false), and the cell of the keys for the key of the pair. ok is false for any other path: a pair whose key is not a constant,
// the pair as a whole or something below its key or its value.
func (k *pairKeyCells) cellOf(path string) (seg string, isKey, ok bool) {
	if len(k.cells) == 0 || !strings.HasPrefix(path, "/") {
		return "", false, false
	}
	idx, end := segAt(path, 0)
	if end >= len(path) || !isIdxSeg(idx) {
		return "", false, false
	}
	field, end := segAt(path, end)
	if end != len(path) || (field != "0" && field != "1") {
		return "", false, false
	}
	seg = k.cells[idx]
	if seg == "" {
		return "", false, false
	}
	return seg, field == "0", true
}

// isMapIter reports whether the symbol is the model of the items of a map: the key and the value of an item come out as one value, so
// a read of the key finds the value that sits in the cell of a constant key.
func isMapIter(sym string) bool {
	return sym == "std::collections::HashMap::iter" || sym == "std::collections::BTreeMap::iter"
}
