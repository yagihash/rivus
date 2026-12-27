package model

import (
	"strings"
	"testing"
)

// shared_fields names two or more different fields from 0.
func TestSharedFields(t *testing.T) {
	bad := map[string]string{
		"one field": "[0]",
		"repeated":  "[0, 0]",
		"negative":  "[0, -1]",
	}
	for name, list := range bad {
		_, err := parseSet(t, "ruleset: t@1\npropagators:\n  - symbol: f\n    flows: [{from: args, to: result}]\n    shared_fields: "+list+"\n")
		if err == nil || !strings.Contains(err.Error(), "shared_fields") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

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
