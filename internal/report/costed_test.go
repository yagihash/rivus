package report

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/taint"
)

// Costed keeps names and not the rules: an instance of a generic function still finds the row that is written without
// type arguments, also when only an earlier analysis of the run had it.
func TestCostedRowsKnowTheModelOfAnInstance(t *testing.T) {
	rules := model.Merge(stubSets(t, "model: t/costed\nlanguage: go\nentries: [{function: example.org/dep.Clean, moves: none}]\n")...)
	of := func(costs ...taint.FuncCost) *Costed { return CostedOf(&taint.Result{FuncCosts: costs}, rules) }
	earlier := of(taint.FuncCost{Func: "example.org/dep.Clean[int]", Dep: true, Adds: 5})
	last := of(taint.FuncCost{Func: "example.org/other.F", Dep: true, Adds: 3})
	last.Keep(earlier)
	var got []string
	for _, r := range last.Rows() {
		if r.HasModel {
			got = append(got, r.Kind+" "+r.Package)
		}
	}
	if want := []string{"package example.org/dep", "function example.org/dep"}; !slices.Equal(got, want) {
		t.Errorf("rows with a model: %v, want %v", got, want)
	}
}
