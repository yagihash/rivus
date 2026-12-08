package taint

import (
	"strings"
	"testing"
)

// A closure that is called in another function than the one that made it (returned, passed as an argument, the body of a
// range over a function): the values it captured are carried by the closure value, and bound where it is called (where it
// is called they are not at hand, so a flow through a captured value would be lost without a word otherwise).
func TestCapturedValuesCarriedByTheClosure(t *testing.T) { checkCase(t, "capcell") }

// The assumed_call of a closure that is passed to the functions of the project which call it is not made (the call binds
// what it captured); a closure that is returned, or handed on to a function without a body, keeps it.
func TestAssumedCallOfACarriedClosure(t *testing.T) {
	res, _ := runCase(t, "capcell")
	got := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindAssumedCall {
			got[strings.TrimPrefix(u.Symbol, "example.com/cases/cases/capcell.")] = true
		}
	}
	for _, fn := range []string{"Apply$1", "Twice$1", "WrittenBack$1", "RangeFunc$1"} {
		if got[fn] {
			t.Errorf("%s: want no assumed_call (the functions it is passed to call it), got %v", fn, got)
		}
	}
	for _, fn := range []string{"makeReader$1", "HandedToLib$1"} {
		if !got[fn] {
			t.Errorf("%s: want the assumed_call to stay, got %v", fn, got)
		}
	}
}

// A call that binds what the closure captured to what the called value carries does not say capture_unbound, even when
// what was captured holds nothing (a constant: the cell holds the closure itself, capBase).
func TestNoCaptureUnboundWhereTheValueCarriesIt(t *testing.T) {
	res, _ := runCase(t, "capcell")
	for _, u := range res.Uncertainties {
		if u.Kind != KindDepthLimit || !strings.HasPrefix(u.Detail, "capture_unbound") {
			continue
		}
		for _, fn := range []string{"makeReader$1", "makeCounter$1", "Apply$1", "Twice$1", "RangeFunc$1", "makeAny$1", "makeAppended$1"} {
			if strings.HasSuffix(u.Symbol, "capcell."+fn) {
				t.Errorf("%s: want no capture_unbound (the call binds it), got %q", fn, u.Detail)
			}
		}
	}
}
