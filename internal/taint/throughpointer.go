package taint

import "github.com/yagihash/rivus/internal/model"

// loadThroughPointer reads what the pointer in an interface refers to into the result of a flow that says through_pointer
// (model.Flow), as a type assertion does (transfer.go). The copy of the shape reads the argument at its root, where a
// parameter does not hold what its pointee holds.
func (s *state) loadThroughPointer(cc *callCtx, to model.Selector, src []Loc) {
	if to.Index < len(cc.roots) {
		s.loadInto(cc.in, Loc{cc.roots[to.Index], ""}, src, true, "propagated by "+cc.sym, nil)
	}
}
