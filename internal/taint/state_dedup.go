package taint

// plainExists reports whether the element is already in the cell with a plain
// reason (no guards, no summary applied). Adding it again changes nothing, and
// the reason for the second time need not be made: most additions of a fixed
// point iteration are of this kind, and a reason is the largest thing made.
func (s *state) plainExists(l Loc, e Elem, from ref, hasFrom bool) bool {
	t := s.targetOf(l, e, false)
	if t.numeric {
		return false // add has something to say about it
	}
	old, ok := t.set[t.e]
	return ok && old != nil && old.plain() && s.sameChainGuards(old, from, hasFrom)
}

// sameChainGuards reports whether the plain hop old and a hop that would
// come from nf have the same guards up their chains. If not, the element
// gets here under other conditions, and it has to be added to be told so.
func (s *state) sameChainGuards(old *why, nf ref, hasNf bool) bool {
	if old.unguarded() || (old.from == nil && !hasNf) || (old.from != nil && hasNf && *old.from == nf) {
		return true
	}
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

// sameFromAsAdd reports whether add of a plain hop that came from nf would leave the guards of the hop old as they are
// without looking at any chain: old is unguarded, or it came from the same place (the two cases where add does not compare
// the chains). The chains are left to add: what they say depends on when they are asked (guardsOfChain keeps its answer
// until a hop is marked unguarded), so a look-ahead that asks earlier than add may give another answer.
func sameFromAsAdd(old *why, nf ref, hasNf bool) bool {
	var nfp *ref
	if hasNf {
		nfp = &nf
	}
	return old.unguarded() || sameFrom(old.from, nfp)
}

// addsNothing reports whether adding the element, with a plain reason (no
// guards, no summary applied), to every one of the locations would change
// nothing at all: it is there already with a plain reason, and the path and the
// cell are as they would be left (add also records that a path was cut short and
// that a cell was widened, which is why those are not skipped).
func (s *state) addsNothing(dsts []Loc, e Elem, from ref, hasFrom, cutToo bool) bool {
	if len(dsts) == 0 {
		return false
	}
	var trunc, widened bool
	for _, l := range dsts {
		t := s.targetOf(l, e, false)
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
		if !ok || old == nil || !old.plain() {
			return false
		}
		if cut {
			// a cut or widened target: only where add compares nothing but where the hop came from
			if !sameFromAsAdd(old, from, hasFrom) {
				return false
			}
		} else if !s.sameChainGuards(old, from, hasFrom) {
			return false
		}
		// add records that a path was cut and that a cell was widened, and puts nothing else (the notes of the
		// cut are on a hop that is kept only): it is done here for the ones that are left
		if t.trunc {
			trunc = true
		}
		if t.widened {
			widened = true
		}
	}
	s.truncated = s.truncated || trunc
	s.widened = s.widened || widened
	return true
}

func sameFrom(a, b *ref) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
