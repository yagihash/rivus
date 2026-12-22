package main

import (
	"reflect"
	"strings"
	"testing"
)

// TestParseResultIgnoresGuardedByCheck checks that the note of a check before the sink does not make the row of a finding uncertain,
// and that the other notes of the finding still do.
func TestParseResultIgnoresGuardedByCheck(t *testing.T) {
	res, err := ParseResult(strings.NewReader(`{"findings":[{"source":{"position":{"file":"a.go","line":1,"column":1}},"sink":{"position":{"file":"a.go","line":9,"column":1}},
		"uncertainties":[{"kind":"guarded_by_check","position":{"file":"a.go","line":5,"column":2},"func":"f"},
		{"kind":"dynamic_dispatch","position":{"file":"a.go","line":6,"column":2},"func":"f","candidates":["g"]}]}]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := res.Findings[0].Kinds, []string{"dynamic_dispatch"}; !reflect.DeepEqual(got, want) {
		t.Errorf("kinds: got %q, want %q", got, want)
	}
	for _, n := range append(append([]string{}, res.Findings[0].Notes...), res.Findings[0].Places...) {
		if strings.HasPrefix(n, "guarded_by_check") {
			t.Errorf("a note of the check is counted: %s", n)
		}
	}
}
