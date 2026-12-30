package model

import (
	"strings"
	"testing"
)

// An alias flow may name the cell of all the values of a map (`arg0[]`: HashMap::values hands out the values and not the keys), and a
// cell of any other kind stays refused: the analysis knows what an alias of a cell is only for the cells it handles.
func TestAliasOfTheValuesCell(t *testing.T) {
	set := func(from string) RuleSet {
		return RuleSet{Name: "t@1", Propagators: []Propagator{{Symbol: "f", Flows: []Flow{{From: from, To: "result", Alias: true}}}}}
	}
	if _, err := Build(set("arg0[]"), "test.yaml", false); err != nil {
		t.Errorf("alias of arg0[]: %v", err)
	}
	err := ValidateFlows(set("arg0[k]").Propagators[0].Flows, "row")
	if err == nil || !strings.Contains(err.Error(), why(RefusedAliasFromCell)) {
		t.Errorf("alias of arg0[k]: %v", err)
	}
}

// The analysis reads from the rules which symbols hand out the cell of the values: only an alias flow from `argN[]` is one, an alias of a
// whole argument is not (so that no symbol is decided by its name, and a `[]` alias is never taken for a whole one).
func TestAliasValueCells(t *testing.T) {
	a := built(t, "test.yaml", RuleSet{Name: "a@1", Propagators: []Propagator{
		{Symbol: "vals", Flows: []Flow{{From: "arg0[]", To: "result", Alias: true}}},
		{Symbol: "whole", Flows: []Flow{{From: "arg0", To: "result", Alias: true}}},
		{Symbol: "plain", Flows: []Flow{{From: "arg0[]", To: "result"}}},
	}})
	got := Merge(a).AliasValueCells()
	if len(got) != 1 || !got["vals"] {
		t.Errorf("AliasValueCells = %v, want only vals", got)
	}
}
