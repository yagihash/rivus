package model

import (
	"strings"
	"testing"
)

// An alias flow may name the cell of all the values of a map (`arg0[]`: HashMap::values hands out the values and not the keys), and a
// cell of any other kind stays refused: the analysis knows what an alias of a cell is only for the cells it handles.
func TestAliasOfTheValuesCell(t *testing.T) {
	if _, err := parseSet(t, "ruleset: t@1\npropagators:\n  - symbol: f\n    flows: [{from: \"arg0[]\", to: result, alias: true}]\n"); err != nil {
		t.Errorf("alias of arg0[]: %v", err)
	}
	_, err := parseSet(t, "ruleset: t@1\npropagators:\n  - symbol: f\n    flows: [{from: \"arg0[k]\", to: result, alias: true}]\n")
	if err == nil || !strings.Contains(err.Error(), "alias needs the whole argument") {
		t.Errorf("alias of arg0[k]: %v", err)
	}
}

// The analysis reads from the rules which symbols hand out the cell of the values: only an alias flow from `argN[]` is one, an alias of a
// whole argument is not (so that no symbol is decided by its name, and a `[]` alias is never taken for a whole one).
func TestAliasValueCells(t *testing.T) {
	a, err := parseSet(t, "ruleset: a@1\npropagators:\n  - symbol: vals\n    flows: [{from: \"arg0[]\", to: result, alias: true}]\n  - symbol: whole\n    flows: [{from: arg0, to: result, alias: true}]\n  - symbol: plain\n    flows: [{from: \"arg0[]\", to: result}]\n")
	if err != nil {
		t.Fatal(err)
	}
	got := Merge(a).AliasValueCells()
	if len(got) != 1 || !got["vals"] {
		t.Errorf("AliasValueCells = %v, want only vals", got)
	}
}
