package main

import (
	"slices"
	"testing"
)

// The rows of calls with on call the method of an operand, found in the class of the operand, what it inherits and its
// subtypes; a name that nothing has is said and counted.
func TestDartCallsOnMethodOfOperand(t *testing.T) {
	t.Skip("a calls row of a model file has no key yet for on and self_strip_suffix (testdata/*/cases/callson/rules.yaml)")
	rep := dartFixture(t, "callson").analyze(t, nil)
	var got []string
	for f := range sourceFuncs(rep) {
		got = append(got, f)
	}
	slices.Sort(got)
	want := []string{"dynamicNode", "hooked", "inherited", "mixedIn", "registered", "stripped", "throughSubtype", "unsuffixed", "validated", "whole"}
	if !slices.Equal(got, want) {
		t.Errorf("findings start in %v, want %v", got, want)
	}
	u := rep.Summary.CallsOnUnresolved
	if u == nil {
		t.Fatalf("no calls_on_unresolved in the summary")
	}
	var at []string
	for _, s := range u.Sites {
		at = append(at, s.Func[len("package:callson/main.dart#"):])
	}
	slices.Sort(at)
	if u.Count != 2 || !slices.Equal(at, []string{"missing", "noValue"}) {
		t.Errorf("calls_on_unresolved = %d at %v, want 2 at missing and noValue", u.Count, at)
	}
}
