package model

import (
	"strings"
	"testing"
)

// With several symbols that clash, the error names the same one every time (the first by name), not the one that the map gave first.
func TestAliasArgsErrorNamesTheFirstSymbol(t *testing.T) {
	a, c := RuleSet{Name: "a@1"}, RuleSet{Name: "c@1"}
	for _, s := range []string{"s7", "s3", "s9", "s1", "s5", "s8", "s2"} {
		a.Propagators = append(a.Propagators, Propagator{Symbol: s, Flows: []Flow{{From: "arg0", To: "result", Alias: true}}})
		c.Propagators = append(c.Propagators, Propagator{Symbol: s, Flows: []Flow{{From: "arg1", To: "result", Alias: true}}})
	}
	ra, rc := built(t, "test.yaml", a), built(t, "test.yaml", c)
	for i := 0; i < 40; i++ {
		err := Merge(ra, rc).Validate()
		if err == nil || !strings.HasPrefix(err.Error(), "s1: ") {
			t.Fatalf("run %d: %v, want the error of s1", i, err)
		}
	}
}
