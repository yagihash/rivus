package taint

import (
	"fmt"
	"testing"
)

// A join of a widened output (the whole parameter, and the step of a captured value) with one that has a part below
// that step: the part is not the whole's, because a read of the whole leaves out what is below a step that holds a
// captured value (dropCaps). Dropping it loses the flow of what the closure captured.
func TestJoinKeepsPartBelowCapStep(t *testing.T) {
	mk := func(paths ...string) *Summary {
		var es []OutElem
		for _, p := range paths {
			es = append(es, OutElem{E: ParamElem(0, p)})
		}
		return &Summary{Func: "m.f", Outputs: []Output{{Kind: OutParam, Index: 1, Elems: es}}}
	}
	has := func(s *Summary, p string) bool {
		for _, oe := range s.Outputs[0].Elems {
			if oe.E.Path() == p {
				return true
			}
		}
		return false
	}
	// the part below the step of the capture has no element at that step: it stays
	j := joinSummaries(mk(""), mk("/x/cap:X:0/f0"))
	if !has(j, "/x/cap:X:0/f0") || !has(j, "") {
		t.Errorf("join of the whole and a part below a cap step lost one: %v", j.Outputs[0].Elems)
	}
	// the part below the step is the step's: absorbed (no ping-pong with widen)
	j = joinSummaries(mk("/x/cap:X:0"), mk("/x/cap:X:0/f0"))
	if has(j, "/x/cap:X:0/f0") || !has(j, "/x/cap:X:0") {
		t.Errorf("join of the cap step and a part below it: %v", j.Outputs[0].Elems)
	}
	// control: a part that does not pass a cap step is still the whole's
	j = joinSummaries(mk(""), mk("f0"))
	if has(j, "f0") || !has(j, "") {
		t.Errorf("join of the whole and a plain part: %v", j.Outputs[0].Elems)
	}
}

// widen folds a part below a second captured-value step into the first step, which does not read it (absorbWhole), so a
// join can give it back. Joined with the same summary over and over, the output must still come to rest.
func TestJoinSettlesWithNestedCapParts(t *testing.T) {
	for _, nested := range []int{1, maxOutElems - 2, maxOutElems, maxOutElems + 5} {
		cur := &Summary{Func: "m.f", Outputs: []Output{{Kind: OutParam, Index: 1, Elems: []OutElem{{E: ParamElem(0, "/cap:X:0")}}}}}
		for i := range nested {
			cur.Outputs[0].Elems = append(cur.Outputs[0].Elems, OutElem{E: ParamElem(0, fmt.Sprintf("/cap:X:0/cap:Y%d:0", i))})
		}
		j := cur
		var seen []string
		for range 6 {
			j = joinSummaries(j, cur)
			seen = append(seen, j.signature())
		}
		if seen[len(seen)-1] != seen[2] || seen[2] != seen[3] {
			t.Errorf("%d nested parts: the join does not settle: %q", nested, seen)
		}
	}
}
