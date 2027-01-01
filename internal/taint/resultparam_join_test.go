package taint

import (
	"fmt"
	"testing"
)

// A join that leaves out aliases of the cells of a parameter keeps that the result is the parameter; one that leaves out an
// alias of the result does not.
func TestJoinResultIsParamAndCutAliases(t *testing.T) {
	mk := func(kind string) *Summary {
		sum := &Summary{Func: "m.f", ResultIsParam: true}
		for i := range maxAliasOuts + 1 {
			sum.Aliases = append(sum.Aliases, AliasOut{Kind: kind, Path: fmt.Sprintf("/f%02d", i)})
		}
		return sum
	}
	for kind, want := range map[string]bool{aliasElemHeld: true, OutParam: true, aliasRet: false} {
		j := joinSummaries(mk(kind), mk(kind))
		if !j.AliasesCut || j.ResultIsParam != want {
			t.Errorf("%s: cut %v, result is the parameter %v; want cut, %v", kind, j.AliasesCut, j.ResultIsParam, want)
		}
	}
}
