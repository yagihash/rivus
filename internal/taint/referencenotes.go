package taint

// A note on a path is one of three things for a reader: it can decide whether the flow is there (Notes, Uncertainties; they
// decide Confidence), it says something that helps but does not decide (ReferenceNotes), or it is no uncertainty at all and is
// not told. The rule is by the kind of the note, never by the fixture.

// referenceNote says that the note goes to ReferenceNotes: the order of the execution (concurrency) can change what happens, but
// does not add or take away a flow that the code has.
func referenceNote(n *Uncertainty) bool { return n != nil && n.Kind == KindConcurrency }

// settledDispatch says that the note is a dynamic_dispatch that has one candidate and no reason to doubt it: the callee is
// settled, so the note says nothing. A call whose candidates were narrowed under an assumption (NarrowedFrom: the program is
// read as one that starts at its entry point) can have another callee, and stays; so does closed_world_assumed, which is its
// own kind (the Dart call that was made direct on a world that is not known to be closed) and is not touched here.
func settledDispatch(n *Uncertainty) bool {
	return n != nil && n.Kind == KindDynamicDispatch && len(n.Candidates) == 1 && n.NarrowedFrom == 0
}

// splitNotes is notes without the settled dispatch and without the reference notes, and the reference notes. It gives the slice
// back as it is (no copy) when nothing is to be moved.
func splitNotes(notes []*Uncertainty) (keep, ref []*Uncertainty) {
	move := false
	for _, n := range notes {
		if referenceNote(n) || settledDispatch(n) {
			move = true
			break
		}
	}
	if !move {
		return notes, nil
	}
	for _, n := range notes {
		switch {
		case settledDispatch(n):
		case referenceNote(n):
			ref = append(ref, n)
		default:
			keep = append(keep, n)
		}
	}
	return keep, ref
}
