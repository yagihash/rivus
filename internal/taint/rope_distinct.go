package taint

// A rope shares its parts, and the same part can be in it any number of times: a value that goes through two calls of
// the next levels at each level of a chain has a path whose length grows exponentially with the depth, in a rope that
// grows by a few nodes a level. Reading
// such a path step by step takes time and memory with its length, so what is read from a whole path reads each node once.

// eachDistinct calls f on the records of the rope, each node read once, until f returns false. The records come in the
// order in which they first are in the path: enough for what is a set in the order of first appearance.
func (r *rope) eachDistinct(f func(*stepRec) bool) {
	seen := map[*rope]bool{}
	var stack []*rope
	if r != nil {
		stack = append(stack, r)
	}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		if x.s != nil {
			if !f(x.s) {
				return
			}
			continue
		}
		stack = append(stack, x.r, x.l)
	}
}

// ropeEnds finds the first and the last record of ropes, once for each node.
type ropeEnds struct{ first, last map[*rope]*stepRec }

func newRopeEnds() ropeEnds {
	return ropeEnds{first: map[*rope]*stepRec{}, last: map[*rope]*stepRec{}}
}

func (m ropeEnds) firstOf(r *rope) *stepRec {
	if r.s != nil {
		return r.s
	}
	rec := m.first[r]
	if rec == nil {
		rec = m.firstOf(r.l)
		m.first[r] = rec
	}
	return rec
}

func (m ropeEnds) lastOf(r *rope) *stepRec {
	if r.s != nil {
		return r.s
	}
	rec := m.last[r]
	if rec == nil {
		rec = m.lastOf(r.r)
		m.last[r] = rec
	}
	return rec
}

// factSteps are the steps of the whole path that tell a reader something (shownStep, after keepSeqNotes), for what is a
// set in the order of first appearance: each is there at least once, in that order, and a repeat of a shared part is left
// out. Whether a step with neither a position nor a note is shown depends on the step after it, so besides the records of
// each node, the place where two parts are joined is read: every pair of neighbours of the path is in some node.
func (e *Engine) factSteps(r *rope) []Step {
	k := seqKeeper{eng: e}
	ends := newRopeEnds()
	seen := map[*rope]bool{}
	var out []Step
	// add appends the step of rec if it is shown when next comes after it (nil: nothing does)
	add := func(rec, next *stepRec) {
		one := []Step{rec.step()}
		e.keepSeqNotesWith(&k, one)
		alone := shownStep(one[0], one, 0)
		if next == nil {
			if alone {
				out = append(out, one[0])
			}
			return
		}
		// a step that is shown on its own was added where it was read
		if !alone && shownStep(one[0], []Step{one[0], next.step()}, 0) {
			out = append(out, one[0])
		}
	}
	var walk func(*rope)
	walk = func(x *rope) {
		if x == nil || seen[x] {
			return
		}
		seen[x] = true
		if x.s != nil {
			add(x.s, nil)
			return
		}
		walk(x.l)
		add(ends.lastOf(x.l), ends.firstOf(x.r))
		walk(x.r)
	}
	walk(r)
	return out
}

// omittedNote says that the middle of a long path is not shown (omitted of the total steps of its rope). The
// length of a rope stops at maxRopeLen, so of a path that long the count is only what it has at least.
func omittedNote(omitted, total int) *Uncertainty {
	count := itoa(omitted)
	if total >= maxRopeLen {
		count = "at least " + count
	}
	return newUncertainty(KindDepthLimit, "path_steps_omitted: "+count+
		" steps in the middle of the path were left out (the first "+itoa(maxPathSteps/2)+" and the last "+itoa(maxPathSteps/2)+" are shown)", "")
}
