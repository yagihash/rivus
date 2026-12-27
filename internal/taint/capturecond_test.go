package taint

import (
	"strings"
	"testing"
)

// The condition of a closure that is applied with the values it captured is on a value that no instruction makes: the
// provenance of the condition says that it was not followed, and the findings stand.
func TestProvenanceOfACapturedValue(t *testing.T) {
	checkCase(t, "capturecond")
	res, _ := runCase(t, "capturecond")
	const captured, element = "not followed: a value that a closure captured", "not followed: an element that a library call hands to the function"
	said := map[string]map[string]bool{captured: {}, element: {}}
	for _, f := range res.Findings {
		for _, n := range f.ConditionalNodes {
			for _, u := range n.Provenance.Unresolved {
				if fns, ok := said[u.Detail]; ok {
					_, outer, _ := strings.Cut(n.Function, "capturecond.")
					fns[outer] = true
				}
			}
		}
	}
	for fn, detail := range map[string]string{"Flag$1": captured, "Switched$1": captured, "Two$1": captured, "Given$1": captured, "Element$1": element} {
		if !said[detail][fn] {
			t.Errorf("%s: no condition whose provenance says %q: %v", fn, detail, said)
		}
	}
}

// when_arg_type on an element that a library call hands to a callback: no instruction makes the value, so whether the
// sink applies is not known, and that is noted.
func TestWhenArgTypeOfAnElementGivenToACallback(t *testing.T) {
	res, _ := runCase(t, "recvcond")
	for _, u := range res.Uncertainties {
		if u.Kind == KindDynamicDispatch && strings.HasSuffix(u.Func, "recvcond.FillElement$1") {
			return
		}
	}
	t.Errorf("no %s for FillElement: %+v", KindDynamicDispatch, res.Uncertainties)
}
