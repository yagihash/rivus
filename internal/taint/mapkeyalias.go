package taint

import "github.com/yagihash/rivus/internal/model"

// readsAliasWrite reports whether a read of a constant key of a map (`m["k"]`, `m.get("k")`) found f in the cell of the whole map,
// not in a cell of a key, because of `get_mut` by a key that is not a constant: which key it hands out is not known, so a write
// through it lands beside the cells and may be a write to any key. It reaches the read as an over-approximation, and the note
// (container_element_imprecision) says that the keys are not told apart. The flow is kept. `get_mut` by a constant key writes the
// cell of that key (mapaliascells.go), and `values_mut` and `iter_mut` write every value, so those are not this case. mapRead says
// the value read is a map (a Vec read by an index has no keys).
func (s *state) readsAliasWrite(cc *callCtx, from model.Selector, mapRead bool, f found) bool {
	if !mapRead || from.KeyArg == 0 || s.keyIsUnknown(cc, from) || f.E.Kind == Param {
		return false
	}
	for i := 0; i < len(f.Cell.Path); {
		seg, end := segAt(f.Cell.Path, i)
		if seg == "[]" || seg == "[k]" || isKeySeg(seg) {
			return false
		}
		i = end
	}
	// values_mut and iter_mut write to every value: the read of a key finds what was written to it, not an over-approximation
	return !s.writtenToEveryKey(f.Cell)
}
