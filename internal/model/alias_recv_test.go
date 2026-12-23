package model

import (
	"strings"
	"testing"
)

// The receiver and the first argument of a method are two arguments, so two sets may not name one
// each as the one that the result is the same storage as. In sets with self_first they are one.
func TestAliasOfReceiverAndFirstArgument(t *testing.T) {
	sets := func(header string) *Rules {
		t.Helper()
		a, err := parseSet(t, "ruleset: a@1\n"+header+"propagators:\n  - symbol: f\n    flows: [{from: recv, to: result, alias: true}]\n")
		if err != nil {
			t.Fatal(err)
		}
		b, err := parseSet(t, "ruleset: b@1\n"+header+"propagators:\n  - symbol: f\n    flows: [{from: arg0, to: result, alias: true}]\n")
		if err != nil {
			t.Fatal(err)
		}
		return Merge(a, b)
	}
	if err := sets("").Validate(); err == nil || !strings.Contains(err.Error(), "more than one model has an alias flow") {
		t.Errorf("recv and arg0 of one symbol: %v", err)
	}
	if err := sets("self_first: true\n").Validate(); err != nil {
		t.Errorf("recv and arg0 in sets with self_first: %v", err)
	}
}
