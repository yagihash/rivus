package model

import (
	"testing"
)

// Rules.SharedFields gives them by symbol and field name.
func TestSharedFieldsBySymbol(t *testing.T) {
	rs := built(t, "test.yaml", RuleSet{Name: "t@1", Propagators: []Propagator{
		{Symbol: "f", Flows: []Flow{{From: "args", To: "result"}}, SharedFields: []int{0, 1}},
	}})
	got := Merge(rs).SharedFields()
	if len(got) != 1 || !got["f"]["0"] || !got["f"]["1"] || got["f"]["2"] {
		t.Errorf("SharedFields = %v", got)
	}
}
