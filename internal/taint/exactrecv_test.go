package taint

import (
	"regexp"
	"testing"
)

// A call through an interface whose receiver the function made from a value of one concrete type goes to that type's
// method for certain: the flow has no dynamic_dispatch. Where the shape of the function does not say so, the note stays (when the call has
// more than one candidate: with one, the note is not told at all)
// (testdata/go/cases/exactrecv).
func TestExactReceiverHasNoDispatch(t *testing.T) {
	checkCase(t, "exactrecv")
	res, _ := runCase(t, "exactrecv")
	tag := regexp.MustCompile(`@source\(([a-z_]+)\)`)
	want := map[string]bool{ // tag -> the flow carries dynamic_dispatch
		"exact_lit": false, "exact_ptr": false, "exact_conv": false, "exact_phi": false, "exact_assert": false,
		"kept_phi": true, "kept_closure": true, "kept_pointer": true,
		// the shape does not say the type, but the program has one implementation: the call has one candidate, which the output does not tell
		"kept_param": false, "kept_field": false, "kept_assert": false,
	}
	seen := map[string]bool{}
	for _, f := range res.Findings {
		m := tag.FindStringSubmatch(f.Source.Snippet)
		if m == nil {
			continue
		}
		dispatch := false
		for _, u := range f.Uncertainties {
			if u.Kind == KindDynamicDispatch {
				dispatch = true
			}
		}
		seen[m[1]] = true
		if w, ok := want[m[1]]; ok && w != dispatch {
			t.Errorf("%s: dynamic_dispatch on the flow = %v, want %v (%+v)", m[1], dispatch, w, f.Uncertainties)
		}
	}
	for k := range want {
		if !seen[k] {
			t.Errorf("%s: no finding", k)
		}
	}
}
