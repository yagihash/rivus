package model

import "testing"

// built is the set that Build makes of rows written as Go values.
func built(t *testing.T, origin string, rs RuleSet) *RuleSet {
	t.Helper()
	got, err := Build(rs, origin, false)
	if err != nil {
		t.Fatal(err)
	}
	return got
}
