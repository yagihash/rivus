package taint

// The kinds of note that say a step of a path rests on a guess about code that was not read or not lowered.
func isAssumption(kind string) bool {
	switch kind {
	case KindUnmodeledLibraryCall, KindUnresolvedCallee, KindUnsupported:
		return true
	}
	return false
}

// assumes says whether a step of the path carries a note of a guess.
func (r *rope) assumes() bool {
	found := false
	r.eachRec(func(rec *stepRec) bool {
		for _, n := range rec.notes() {
			found = found || isAssumption(n.Kind)
		}
		return !found
	})
	return found
}

// Assumed says whether the path that is kept for the element has a step that rests on a guess: a call that has no model
// and no body, a function value that is not known, or a construct that is not followed. One path is kept for an element,
// the shortest, so another one without a guess may exist and not be told.
func (e OutElem) Assumed() bool { return e.Steps.assumes() }

// Assumed is OutElem.Assumed for the way to a sink.
func (r *SinkReach) Assumed() bool { return r.Steps.assumes() }
