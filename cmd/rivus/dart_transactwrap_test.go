package main

import (
	"regexp"
	"testing"
)

// Adapters wrap one another three deep, and each transact gives its own closure to the transact of the one it holds: a
// recursion through an interface that takes closures. The analysis comes to an end, and no flow through it is lost. A
// function of lib.dart that ends in F has a flow, one that ends in C has none.
func TestDartWrappedTransactConvergesAndKeepsFlows(t *testing.T) {
	fx := dartFixture(t, "transactwrap")
	rep := fx.analyze(t, nil, "-timeout", "60s")
	if !rep.Stats.Converged {
		t.Error("the analysis did not converge")
	}
	cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "lib.dart"), -1)
	if len(cases) != 4 {
		t.Fatalf("%d cases in the fixture, want 4", len(cases))
	}
	seen := sourceFuncs(rep)
	for _, m := range cases {
		name := m[1]
		if want := name[len(name)-1] == 'F'; seen[name] != want {
			t.Errorf("%s: finding %v, want %v", name, seen[name], want)
		}
	}
}
