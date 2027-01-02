package taint

// heldBehindElem is findBehindElem with its answers kept. Summaries that are applied ask about the same places again and
// again: a function that adds a node to a recursive tree asks many times more often than there are places.
//
// The answer is made of the place, what is fixed for a function (its depth, its numbering of values, the declared types)
// and the tables of the aliases (ptrAlias, copyOf, elemHeld, elemCopies). So an answer is kept
//   - only once the tables are whole (locsFinal): buildPtrAlias still adds to them before that,
//   - until the tables are made again (collectPtrStores),
//   - not past a limit (pastLimit): the walks leave off there, and what they give may be a part.
//
// The slice is the one that is kept: the caller reads it and does not write into it.
func (s *state) heldBehindElem(l Loc) []Loc {
	if !s.isGo {
		return nil
	}
	if out, ok := s.behindElem[l]; ok {
		return out
	}
	out := s.findBehindElem(l)
	if s.locsFinal && !s.pastLimit() {
		if s.behindElem == nil {
			s.behindElem = map[Loc][]Loc{}
		}
		s.behindElem[l] = out
	}
	return out
}
