package taint

import "strings"

// isAssumption says whether a step rests on a guess about code that was not read or not lowered. A call that is not read
// is an unmodeled hop, whatever the kind of its note says why (an interface method with no implementation, reflection, a
// body that is left unread, a limit); the notes of the other kinds do not tell, as they are on calls that were read too.
// The two kinds tell the guesses that are not such a hop.
func isAssumption(rec *stepRec) bool {
	if strings.HasSuffix(rec.Desc, unmodeledSuffix) {
		return true
	}
	for _, n := range rec.notes() {
		if n.Kind == KindUnresolvedCallee || n.Kind == KindUnsupported {
			return true
		}
	}
	return false
}

// assumes says whether a step of the path rests on a guess.
func (r *rope) assumes() bool {
	found := false
	r.eachRec(func(rec *stepRec) bool {
		found = isAssumption(rec)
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
