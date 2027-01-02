package taint

// plainExists reports whether the element is already in the cell with a plain
// reason (no guards, no summary applied). Adding it again changes nothing, and
// the reason for the second time need not be made: most additions of a fixed
// point iteration are of this kind, and a reason is the largest thing made.
// m is the mark with which it arrives: it may lower the mark of the entry.
func (s *state) plainExists(l Loc, e Elem, from ref, hasFrom bool, m flowMark) bool {
	p := s.placeOf(l)
	return s.plainExistsAt(&p, e, from, hasFrom, m)
}

// plainExistsAt is plainExists for a location that is placed already.
func (s *state) plainExistsAt(p *place, e Elem, from ref, hasFrom bool, m flowMark) bool {
	t := s.targetAt(p, e, false)
	if t.numeric {
		return false // add has something to say about it
	}
	old, ok := t.set[t.e]
	if !ok || old == nil || !old.plain() || s.seededFunc(e, old) || !s.sameChainGuards(old, from, hasFrom) {
		return false
	}
	s.lowerMark(ref{t.loc, t.e}, s.targetMark(t, m))
	return true
}

// sameChainGuards reports whether the plain hop old and a hop that would
// come from nf have the same guards up their chains. If not, the element
// gets here under other conditions, and it has to be added to be told so.
func (s *state) sameChainGuards(old *why, nf ref, hasNf bool) bool {
	if old.unguarded() || (old.from == nil && !hasNf) || (old.from != nil && hasNf && *old.from == nf) {
		return true
	}
	s.chainWalks++
	var og, ng []Guard
	var oo, no bool
	if old.from != nil {
		og, oo = s.guardsOfChain(old.from.Loc, old.from.E)
	}
	if hasNf {
		ng, no = s.guardsOfChain(nf.Loc, nf.E)
	}
	return !oo && !no && sameGuards(og, ng)
}

// addsNothing reports whether adding the element, with a plain reason (no
// guards, no summary applied), to every one of the locations would change
// nothing at all: it is there already with a plain reason, and the path and the
// cell are as they would be left (add also records that a path was cut short and
// that a cell was widened, which is why those are not skipped).
func (s *state) addsNothing(dsts []place, e Elem, from ref, hasFrom, cutToo bool, m flowMark) bool {
	if len(dsts) == 0 {
		return false
	}
	var trunc, widened, capLost bool
	for i := range dsts {
		s.dstsChecked++
		t := s.targetAt(&dsts[i], e, false)
		if t.numeric {
			continue // add leaves it out
		}
		// a cut or widened target is left to add, unless the caller says that the hop has nothing that add compares
		// besides what is looked at here (cutToo): the guards of the call that the caller puts on the hop are not
		cut := t.trunc || t.widened
		if cut && !cutToo {
			return false
		}
		if t.set == nil {
			return false
		}
		old, ok := t.set[t.e]
		if !ok || old == nil || !old.plain() || s.seededFunc(e, old) {
			return false
		}
		if !s.sameChainGuards(old, from, hasFrom) {
			return false
		}
		// (when a later destination has the element added after all, add lowers it again: the same mark)
		s.lowerMark(ref{t.loc, t.e}, s.targetMark(t, m))
		// add records that a path was cut and that a cell was widened, and puts nothing else (the notes of the
		// cut are on a hop that is kept only): it is done here for the ones that are left
		if t.trunc {
			trunc = true
		}
		if t.widened {
			widened = true
		}
		if t.capLost {
			capLost = true
		}
	}
	s.truncated = s.truncated || trunc
	s.widened = s.widened || widened
	s.capMerged = s.capMerged || capLost
	return true
}

func sameFrom(a, b *ref) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
