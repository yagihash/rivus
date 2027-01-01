package taint

import (
	"cmp"
	"fmt"
	"slices"
)

// An analysis with function values given (funcspec.go) finds what the general analysis of the function cannot: a flow that
// starts at a source inside the function and reaches a sink through a function value that it was given has no parameter to be
// a part of the summary, so it is a finding of that analysis alone. The findings of the analyses with function values are kept
// (specEntry.found) and joined into the result: one finding for each source and sink. Those of the other
// analyses (a constant, a branch, an origin) are not: the general analysis finds all that they find.
//
// Such a finding holds for the callers that gave those values. A value is given only where a caller's argument holds it, so
// there is no combination of values here that no caller made.

// mergeFinding joins a way that a source reaches a sink into merged: the labels of both, the lower mark, and of the two paths
// the one of the higher decision, or the shorter one.
func mergeFinding(merged map[findingKey]*rawFinding, k findingKey, rf *rawFinding, mark flowMark) {
	cur := merged[k]
	if cur == nil {
		cp := *rf
		cp.labels = map[string]bool{}
		for l := range rf.labels {
			cp.labels[l] = true
		}
		cp.mark = mark
		merged[k] = &cp
		return
	}
	for l := range rf.labels {
		cur.labels[l] = true
	}
	cur.mark = cur.mark.meet(mark)
	if rf.decision > cur.decision || rf.decision == cur.decision && rf.steps.len() < cur.steps.len() {
		cur.steps, cur.guards, cur.decision = rf.steps, rf.guards, rf.decision
	}
}

// specFound are the findings of an analysis with function values, with those of the earlier analysis of the same key.
func specFound(s *state, prev *specEntry) map[findingKey]*rawFinding {
	found := map[findingKey]*rawFinding{}
	for k, rf := range s.findings {
		mergeFinding(found, k, rf, rf.markIn(s.staleMarks))
	}
	if prev != nil {
		for k, rf := range prev.found {
			mergeFinding(found, k, rf, rf.mark)
		}
	}
	return found
}

// specOrder is the text of what an analysis was made for, which its key numbers (specKeys) in the order that the strings came:
// the analyses are gone over in the order of this, so that which of two equal paths is shown does not depend on -workers.
func specOrder(fn string, seeds []funcSeed, consts []constSeed, passed []branchSeed, live []bool, origins map[int]*originSet, depth int) string {
	keys := map[int]string{}
	for i, o := range origins {
		keys[i] = o.key
	}
	// a constant.Value is a pointer to fmt: its text is written
	vals := make([]string, len(passed))
	for i, c := range passed {
		vals[i] = fmt.Sprintf("%d=%s", c.param, c.val.ExactString())
	}
	// fmt writes the keys of a map in order
	return fmt.Sprintf("%q %d %#v %#v %q %v %#v", fn, depth, seeds, consts, vals, live, keys)
}

// addSpecFindings joins the findings of the analyses with function values into merged, as those of two functions are joined.
func (e *Engine) addSpecFindings(merged map[findingKey]*rawFinding) {
	var ents []*specEntry
	for _, ent := range e.specs {
		if len(ent.found) > 0 {
			ents = append(ents, ent)
		}
	}
	slices.SortFunc(ents, func(a, b *specEntry) int { return cmp.Compare(a.order, b.order) })
	for _, ent := range ents {
		for k, rf := range ent.found {
			mergeFinding(merged, k, rf, rf.mark)
		}
	}
}
