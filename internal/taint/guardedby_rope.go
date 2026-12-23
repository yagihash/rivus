package taint

import "github.com/yagihash/rivus/internal/sg"

// The walk of a rope for guarded_by. The seeds of the functions are added to in the order of the path, so a part that is
// there again cannot be left out without a look: it is walked again when a seed was added since it was walked, or would
// be now. Otherwise all it does is to make its last step in each function the last one, which is done at once. A node is
// walked at most once for each value that was added, plus once.

// leftStep is the last step of a part of a path in one of its functions.
type leftStep struct {
	pf       *pathFunc
	ins      []*sg.Instr
	returned bool
}

type ropeWalk struct {
	*pathWalk
	ends ropeEnds
	// walked is how many seeds had been added when the node was last walked
	walked map[*rope]int
	lasts  map[*rope][]leftStep // in the order of pathFunc.idx
}

func (w *pathWalk) rope(r *rope) {
	rw := &ropeWalk{pathWalk: w, ends: newRopeEnds(), walked: map[*rope]int{}, lasts: map[*rope][]leftStep{}}
	rw.walk(r)
}

func (w *ropeWalk) walk(r *rope) {
	if r == nil {
		return
	}
	if r.s != nil {
		w.step(r.s.Func, r.s.pos.pos(), r.s.kind)
		return
	}
	if grown, ok := w.walked[r]; ok && grown == w.grown && w.skip(r) {
		return
	}
	w.walked[r] = w.grown
	w.walk(r.l)
	w.walk(r.r)
}

// skip does what walking r again would do, when it would add no seed: false when it would (the caller walks it).
func (w *ropeWalk) skip(r *rope) bool {
	grown := w.grown
	// the way into the part is not in the part: it depends on where the path was
	w.move(w.ends.firstOf(r).Func)
	if w.grown != grown {
		return false
	}
	lasts := w.lastsOf(r)
	for _, l := range lasts {
		// what is pending is carried on by the first step of the part in the function
		for _, v := range l.pf.lastSeed {
			if !l.pf.seeds[v] {
				return false
			}
		}
	}
	for _, l := range lasts {
		l.pf.leave(l.ins, l.returned)
	}
	w.prev = w.at(w.ends.lastOf(r).Func)
	return true
}

// lastsOf is the last step of r in each function it has a step in. r was walked: its functions are known.
func (w *ropeWalk) lastsOf(r *rope) []leftStep {
	if l, ok := w.lasts[r]; ok {
		return l
	}
	var out []leftStep
	if r.s != nil {
		if pf := w.at(r.s.Func); pf != nil {
			if ins := w.stepAt(pf, r.s.pos.pos()); len(ins) > 0 {
				out = []leftStep{{pf, ins, r.s.kind == stepReturn}}
			}
		}
	} else {
		out = laterSteps(w.lastsOf(r.l), w.lastsOf(r.r))
	}
	w.lasts[r] = out
	return out
}

// laterSteps merges the last steps of two parts of which b comes after a.
func laterSteps(a, b []leftStep) []leftStep {
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}
	out := make([]leftStep, 0, max(len(a), len(b)))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch x, y := a[i].pf.idx, b[j].pf.idx; {
		case x < y:
			out = append(out, a[i])
			i++
		case x > y:
			out = append(out, b[j])
			j++
		default:
			out = append(out, b[j])
			i++
			j++
		}
	}
	return append(append(out, a[i:]...), b[j:]...)
}
