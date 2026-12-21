package model

import (
	"strings"
	"testing"
)

// A runs row names a library function that runs its receiver; the row is not a propagator, so the function has no model
// in the sense of HasModel.
func TestRunsReceiverRows(t *testing.T) {
	rs, err := parseSet(t, "ruleset: t@1\nruns:\n  - symbol: dart:core#Iterable.toList\n    runs: receiver\n")
	if err != nil {
		t.Fatal(err)
	}
	r := Merge(rs)
	if !r.RunsReceiver("dart:core#Iterable.toList") || r.RunsReceiver("dart:core#Iterable.map") {
		t.Errorf("RunsRecv = %v", r.RunsRecv)
	}
	if r.HasModel("dart:core#Iterable.toList") {
		t.Error("a runs row made a model of the function")
	}
	var none *Rules
	if none.RunsReceiver("dart:core#Iterable.toList") {
		t.Error("no rules run a receiver")
	}
}

func TestRunsRowIsChecked(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"unknown operand", "runs:\n  - symbol: a#B.c\n    runs: arg0\n", "want receiver"},
		{"no symbol", "runs:\n  - runs: receiver\n", "symbol is required"},
		{"space", "runs:\n  - symbol: \" a#B.c\"\n    runs: receiver\n", "space around"},
	} {
		_, err := parseSet(t, "ruleset: t@1\n"+c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}
