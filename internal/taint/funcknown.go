package taint

// Whether the functions that a cell holds are all that a value read from it may be. A part of a parameter in the same place
// is a value that the caller has, and it may be any function: `g ?? id` with a parameter g, or a field that holds a
// function of its own and that a method sets to what it was given. Only an analysis that was given all the functions of
// that parameter (funcspec.go) knows it. A call of a value whose functions are not all known puts what goes through it
// in one place (saysCallee is not set on its notes): one of the others may move a field to another.
//
// What is not seen: a value that nothing was put in the cell for (the result of a call of a function that is not read,
// that was given nothing).

// funcsAllKnown says it of what is read at a place that holds functions. Only what is there counts, not what is stored below
// it (the values that a closure captured).
func (s *state) funcsAllKnown(read []found) bool {
	for _, f := range read {
		if f.Rel == "" && f.E.Kind == Param && !s.givenAll(f.E) {
			return false
		}
	}
	return true
}

// givenAll says whether the analysis was given all the functions that the part of a parameter e may be.
func (s *state) givenAll(e Elem) bool {
	if s.spec == nil {
		return false
	}
	for _, sd := range s.spec.seeds {
		if r, _, _ := pathMatch(e.Path(), sd.path); r == relSame && sd.param == int(e.Param) && !sd.open {
			return true
		}
	}
	return false
}
