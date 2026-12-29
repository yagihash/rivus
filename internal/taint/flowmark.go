package taint

import "strings"

// Marks of how an element got where it is. The first three are carried only by the runs that collect the sinks inside
// dependencies (Options.DependencySinks), and decide whether a flow to a sink inside a dependency is a finding or a note
// (settleDependencyFindings). The two of a place (placeMarks) are carried only where the rules pair a sink at the making
// of an object with a sink at a read of a field of it (madeplace.go), and decide whether the second is left out. In the
// other runs every mark is 0.
//
// A mark is not part of the element (Elem): a cell, an output and a sink hold one entry for each element, as in a run
// without marks, so what is found, its first reason and the limits that count elements do not move. The entry has the
// marks that every way to it has in common (meet): one way without a mark takes the mark away. That is the same as
// keeping the marked and the unmarked element apart and not adding the marked one beside the unmarked one, and for two
// ways with different marks it gives the same answer to the question that the marks are for, "has every way here been
// widened and then gone through a guess?", after any further steps (flowmark_test.go checks all combinations).

// flowMark is what happened to an element on its way. then puts what happens later after it, meet joins two ways.
type flowMark uint8

const (
	// markWidened: the value was spread over more than it is: a write was cut at the depth limit, it was read below a cell
	// that was cut, or a cell or an output of a summary was widened.
	markWidened flowMark = 1 << iota
	// markGuessed: a call that has no body and no model carried it (unmodeled).
	markGuessed
	// markWidenedThenGuessed: it was widened and after that carried by such a call. It stands alone: the other two are
	// not kept beside it, as nothing that happens later changes it.
	markWidenedThenGuessed
	// markMade: a call whose sink reads the value put it in a field of the object it made, and nothing has taken it out of
	// that place or written it there since. It is on an entry only if it is on every way (meet).
	markMade
	// markCut: the value left the place it had: it was read out of an object or written into one, or a model or an unread
	// call made something of it. It takes markMade away from what comes before it (then), so it is on an entry if it is
	// on any way (meet): a summary that reads q.URL.Path says so of whatever the caller put there.
	markCut

	placeMarks = markMade | markCut
)

// then is the mark of an element that had m and then went through what gave later.
func (m flowMark) then(later flowMark) flowMark {
	place := (m | later) & markCut
	if later&markMade != 0 || m&markMade != 0 && later&markCut == 0 {
		place |= markMade
	}
	return (m &^ placeMarks).thenGuess(later&^placeMarks) | place
}

// thenGuess is then for the marks that are not of a place.
func (m flowMark) thenGuess(later flowMark) flowMark {
	if (m|later)&markWidenedThenGuessed != 0 || m&markWidened != 0 && later&markGuessed != 0 {
		return markWidenedThenGuessed
	}
	return m | later
}

// meet is the mark of an element that got to one place by a way with m and by a way with n.
func (m flowMark) meet(n flowMark) flowMark {
	return (m &^ placeMarks).meetGuess(n&^placeMarks) | m&n&markMade | (m|n)&markCut
}

// meetGuess is meet for the marks that are not of a place.
func (m flowMark) meetGuess(n flowMark) flowMark {
	switch markWidenedThenGuessed {
	case m:
		return n
	case n:
		return m
	}
	return m & n
}

func (m flowMark) String() string {
	if p := m & placeMarks; p != 0 {
		names := []string{}
		if g := m &^ placeMarks; g != 0 {
			names = append(names, g.String())
		}
		if p&markMade != 0 {
			names = append(names, "made")
		}
		if p&markCut != 0 {
			names = append(names, "cut")
		}
		return strings.Join(names, ",")
	}
	switch m {
	case 0:
		return ""
	case markWidened:
		return "widened"
	case markGuessed:
		return "guessed"
	case markWidened | markGuessed:
		return "guessed,widened"
	}
	return "widened_then_guessed"
}

// markEvent is m when the run carries marks, and 0 when it does not: every mark is made through it.
func (s *state) markEvent(m flowMark) flowMark {
	if s.eng == nil || s.eng.deps == nil {
		return 0
	}
	return m
}

// cellMarks are the marks of the cells that have one.
type cellMarks struct {
	of map[ref]flowMark // nil until an element has a mark
}

func (c *cellMarks) get(r ref) flowMark { return c.of[r] }

// set gives the entry the mark m, 0 to take its mark away.
func (c *cellMarks) set(r ref, m flowMark) {
	if m == 0 {
		delete(c.of, r)
		return
	}
	if c.of == nil {
		c.of = map[ref]flowMark{}
	}
	c.of[r] = m
}

// markOf is the mark with which what was found arrives by the hop that takes it: the mark of the cell's entry, then
// what the read and the hop do to it.
func (s *state) markOf(f found) flowMark {
	m := f.then
	if f.Cut {
		m = s.markEvent(markWidened).then(m)
	}
	if m == markWidenedThenGuessed {
		return m // whatever it was
	}
	return s.marks.get(ref{f.Cell, f.Orig}).then(m)
}

// targetMark is the mark with which an element that arrives with m is put at t.
func (s *state) targetMark(t target, m flowMark) flowMark {
	if t.trunc || t.widened {
		m = m.then(s.markEvent(markWidened))
	}
	return s.placeMark(m)
}

// markIn is the mark of the finding as a state holds it: none where some mark of the state may be too high (stale:
// state.staleMarks).
func (rf *rawFinding) markIn(stale bool) flowMark {
	if stale {
		return 0
	}
	return rf.mark
}

// dropMarks puts the mark lowest in place of every mark that the summary gives. lowest claims nothing about how any value
// got there (no mark, and markCut where places are followed): for a function where some mark may be too high
// (state.staleMarks).
func (sum *Summary) dropMarks(lowest flowMark) {
	for _, o := range sum.Outputs {
		for i := range o.Elems {
			o.Elems[i].mark = lowest
		}
	}
	for _, r := range sum.Sinks {
		r.mark = lowest
	}
}

// lowerMark is the mark of an element that a cell holds and that arrives there again with m. What was copied from the
// cell has to be told of a lower mark: the function is gone over again (state.lowered).
func (s *state) lowerMark(r ref, m flowMark) {
	old := s.marks.get(r)
	if m == markWidenedThenGuessed && old&markMade == 0 {
		return // it takes no mark away (meet)
	}
	if old == 0 && m&markCut == 0 {
		return // no mark is the lowest
	}
	if n := old.meet(m); n != old {
		s.marks.set(r, n)
		s.lowered = true
		if s.lowerVer == nil {
			s.lowerVer = map[Root]int{}
		}
		s.lowerVer[r.Loc.Root]++
	}
}
