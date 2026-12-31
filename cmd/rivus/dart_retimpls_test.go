package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// What a method or getter with several implementations returns is followed (testdata/dart/cases/retimpls: a function whose
// name ends in F has a flow, one that ends in C has none). With more implementations than are asked it is not, and the
// calls of it say so.
func TestDartReturnOfSeveralImpls(t *testing.T) {
	res := dartFixture(t, "retimpls").analyze(t, nil)
	seen := sinkFuncs(res)
	for _, n := range []string{"twoF", "threeF", "oneFieldF", "eightF", "elementF", "inheritedF", "getterF"} {
		if !seen[n] {
			t.Errorf("%s: no finding: the case has a flow", n)
		}
	}
	for _, n := range []string{"twoC", "threeC", "oneFieldC", "allFreshC", "eightC", "elementC", "inheritedC", "getterC", "nineNoted"} {
		if seen[n] {
			t.Errorf("%s: a finding where nothing is followed", n)
		}
	}
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == taint.KindDepthLimit && strings.HasPrefix(u.Detail, "alias_impls:") {
			noted[u.Func[strings.LastIndex(u.Func, "#")+1:]] = true
		}
	}
	if !noted["nineNoted"] || len(noted) != 1 {
		t.Errorf("alias_impls records in %v, want nineNoted only", noted)
	}
}
