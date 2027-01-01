package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// A flow with same_shape from the elements of a value to the elements of a result (`arg0[] -> result[]`) says that each element of
// the result is an element of the source, as it was. A source need not hold everything in its element cells (an Iterable class of
// the project holds its elements in its own fields), so what it holds outside them may be any element, and any part of one.

// moveOutsideElements puts what the source of from holds outside its element cells to dsts, as a whole: where it is in the
// source does not say where it is in an element.
func (s *state) moveOutsideElements(cc *callCtx, from model.Selector, dsts []Loc, hop func(d Loc) func(found) *why) {
	from.Cell = ""
	for _, v := range s.selectVals(cc, from) {
		for _, sl := range s.locs(v) {
			rest := slices.DeleteFunc(s.flatten([]Loc{sl}), isElementOrKey)
			for _, d := range dsts {
				s.put(d, rest, hop(d))
			}
		}
	}
}

// isElementOrKey says whether what was found is below a cell of an element or of a key of what was read: the move of the elements
// has it already, or it is no element (a key).
func isElementOrKey(f found) bool {
	if f.Rel == "" {
		return false
	}
	seg, _ := segAt(f.Rel, 0)
	return strings.HasPrefix(seg, "[") || isKeySeg(seg)
}
