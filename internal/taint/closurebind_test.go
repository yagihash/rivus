package taint

import (
	"strings"
	"testing"
)

// A closure that is made and called in one function, but reaches the call through a φ, a slice, a map or a channel: the
// values it captured are bound at the call (G18, scripts/bench/capture-unbound.md).
func TestClosureBoundThroughContainers(t *testing.T) { checkCase(t, "closurebind") }

// The assumed_call of a closure that every call that may reach it binds is not made (the call applies it, with what it
// captured); one that is given to another function keeps it.
func TestAssumedCallOnlyWhereTheCallsDoNotBindIt(t *testing.T) {
	res, _ := runCase(t, "closurebind")
	got := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindAssumedCall {
			got[u.Symbol] = true
		}
	}
	covered, given := false, false
	for sym := range got {
		covered = covered || strings.HasSuffix(sym, "closurebind.Covered$1")
		given = given || strings.HasSuffix(sym, "closurebind.Given$1")
	}
	if covered {
		t.Errorf("Covered$1: want no assumed_call (the call binds it), got %v", got)
	}
	if !given {
		t.Errorf("Given$1: want the assumed_call to stay, got %v", got)
	}
}
