package taint

import "strings"

// countedCaps are the closures whose /cap: steps count in the depth of a path (-k) as the other steps do, by their
// capBase: those made in a function of a recursion (inNamedCycle). With a free step, such a closure copies what it
// captured one level deeper on every turn of the recursion, and the work grows exponentially with the fields and the
// captured values. What is cut stands for everything below it, and the cut is said (path_limit). nil counts none.
type countedCaps map[string]struct{}

// counts reports whether the step seg ("cap:<closure>" or "cap:<closure>:<i>") is of a closure of c.
func (c countedCaps) counts(seg string) bool {
	if len(c) == 0 {
		return false
	}
	if i := strings.LastIndexByte(seg, ':'); i > len("cap:") {
		seg = seg[:i]
	}
	_, ok := c[seg]
	return ok
}

// countedCaps is made once from the program alone, so that what is counted does not depend on the order in which the
// functions are analysed.
func (e *Engine) countedCaps() countedCaps {
	e.countedCapsOnce.Do(func() {
		if e.prog == nil {
			return
		}
		c := countedCaps{}
		for id, site := range e.closureMakers() {
			if site.fn != nil && e.inNamedCycle(site.fn) {
				c[capBase(closureName(e.root.Relative(id)))] = struct{}{}
			}
		}
		e.counted = c
	})
	return e.counted
}
