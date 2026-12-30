package taint

// The function values that an analysis was given (seedSpec) are in the cells of its parameters when it starts: the
// function did not write them there. An element that is carried on inside the function has its reasons, and a chain of
// reasons that ends at such a seed says that all that happened is that the value the caller has was read and put back,
// as a closure that captured an object does when it is passed to a function that calls it. Written back to the caller, it
// would be a write that no code makes, and two functions that call each other would hand it round and round.
//
// So the summary does not write back a function value whose reason comes from a seed (summarize). A real write of the
// same value in the same cell takes the place of the seed's reason (writeOverFuncSeed), or it would be lost, as the
// first reason of an element is the one that is kept.

// funcSeedDesc is the reason of a function value that seedSpec puts in the cell of a parameter.
const funcSeedDesc = "function value: given to the parameter"

// fromFuncSeed reports whether the chain of reasons from w starts at a function value that seedSpec put there.
// A chain that comes to avoid (if not nil) is told to be one too: it may not be the reason of what it was made of. A chain
// that ends elsewhere (a reason with no origin in the cells of this function, or one too long to follow) is not told
// to be one, so what it says is written back.
func (s *state) fromFuncSeed(w *why, avoid *ref) bool {
	for range maxPathSteps {
		if w == nil {
			return false
		}
		if w.from == nil {
			return w.desc == funcSeedDesc
		}
		if avoid != nil && *w.from == *avoid {
			return true
		}
		w = s.whyOf(*w.from)
	}
	return false
}

// seededFunc reports whether e, which is in a cell with the reason old, is a function value that the analysis was given
// and that nothing in the function is known to have written there. add must be told of every other reason for one, so the
// shortcuts that leave it out (plainExists, addsNothing) do not take it.
func (s *state) seededFunc(e Elem, old *why) bool {
	return s.spec != nil && isFuncElem(e) && s.fromFuncSeed(old, nil)
}

// writeOverFuncSeed gives the element at r (with the reason old, in set) the reason w when old comes from a seed and w
// does not: the function writes the value there itself. alias is as in addShared.
func (s *state) writeOverFuncSeed(set map[Elem]*why, r ref, old, w *why, alias *aliasHop) {
	if !s.seededFunc(r.E, old) || s.fromFuncSeed(w, &r) {
		return
	}
	w = s.keepHop(w, alias)
	if old.unguarded() {
		w.markUnguarded()
	}
	set[r.E] = w
	s.guardEpoch++
}
