package taint

// unmodeledKeepPath is unmodeled for a call of a function value whose cell gave candidates (applyFuncCells): the summaries of the
// candidates are applied already, and what the call does for a value that is not among them is that what goes in comes out at
// the same path. The whole of the arguments is not taken to the result (that is what unmodeled does), because a function value
// that a field holds, called on the result of the call before, would take `name` to `tag` of the record. A function that is not
// in the cell and moves a field to another is not followed (the call keeps its unresolved_callee note).
func (s *state) unmodeledKeepPath(cc *callCtx, note *Uncertainty) {
	dst := s.unmodeledPrepare(cc, note)
	src := valuesLocs(s, cc.argv())
	s.countUnmodeled(cc, func() bool { return len(s.flatten(src)) > 0 })
	// what comes out of a function that is not read is no value of a known type (wholesource.go)
	s.copyAnyType = true
	defer func() { s.copyAnyType = false }()
	// the places are the same, so the summary of the function that has this call keeps them apart (flatCauseOf)
	s.copyLocsKeepingShape(src, dst, unmodeledDesc(cc), cc.in, note)
}
