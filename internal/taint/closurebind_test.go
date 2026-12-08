package taint

import (
	"strings"
	"testing"
)

// A closure that is made and called in one function, but reaches the call through a φ, a slice, a map or a channel: the
// values it captured are bound at the call (the call is where they are needed; without it the flow through them is not followed).
func TestClosureBoundThroughContainers(t *testing.T) { checkCase(t, "closurebind") }

// The assumed_call of a closure that every call that may reach it binds is not made (the call applies it, with what it
// captured); so is the one of a closure given to a function that calls it (the closure value carries what it captured:
// capcells.go).
func TestAssumedCallOnlyWhereTheCallsDoNotBindIt(t *testing.T) {
	res, _ := runCase(t, "closurebind")
	got := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindAssumedCall {
			got[u.Symbol] = true
		}
	}
	covered := false
	for sym := range got {
		covered = covered || strings.HasSuffix(sym, "closurebind.Covered$1") || strings.HasSuffix(sym, "closurebind.Ranged$1") ||
			strings.HasSuffix(sym, "closurebind.Given$1")
	}
	if covered {
		t.Errorf("Covered$1, Ranged$1 or Given$1: want no assumed_call (the call binds it, and the closure goes nowhere else), got %v", got)
	}
}

// A closure that is put in a container which leaves the function (given to another function, returned, written to a global,
// a parameter, sent to a function or a goroutine that receives it) is called where it is not seen: its assumed_call stays, whatever the calls that this function sees.
func TestAssumedCallStaysWhenTheContainerLeaves(t *testing.T) {
	res, _ := runCase(t, "closurebind")
	got := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindAssumedCall {
			got[u.Symbol] = true
		}
	}
	for _, fn := range []string{"SliceGiven$1", "ChanGiven$1", "ChanGoroutine$1", "WrittenToGlobal$1", "makeFns$1", "GivenToCall$1", "IntoParameter$1"} {
		found := false
		for sym := range got {
			found = found || strings.HasSuffix(sym, "closurebind."+fn)
		}
		if !found {
			t.Errorf("%s: want the assumed_call to stay, got %v", fn, got)
		}
	}
}
