package model

import (
	"strings"
	"testing"
)

// The receiver and the first argument of a method are two arguments, so two sets may not name one
// each as the one that the result is the same storage as. In sets with self_first they are one.
func TestAliasOfReceiverAndFirstArgument(t *testing.T) {
	sets := func(selfFirst bool) *Rules {
		t.Helper()
		set := func(name, from string) *RuleSet {
			return built(t, "test.yaml", RuleSet{Name: name, SelfFirst: selfFirst,
				Propagators: []Propagator{{Symbol: "f", Flows: []Flow{{From: from, To: "result", Alias: true}}}}})
		}
		return Merge(set("a@1", "recv"), set("b@1", "arg0"))
	}
	if err := sets(false).Validate(); err == nil || !strings.Contains(err.Error(), "more than one model has an alias flow") {
		t.Errorf("recv and arg0 of one symbol: %v", err)
	}
	if err := sets(true).Validate(); err != nil {
		t.Errorf("recv and arg0 in sets with self_first: %v", err)
	}
}
