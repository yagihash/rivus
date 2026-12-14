package main

import "testing"

// An object put into a collection that a top-level variable holds and written through another handle of the collection
// (testdata/dart/cases/globalalias): the object in the literal of a local list (localLiteralF) has its finding; the object that
// add() put into the top-level list (globalAliasM), or into a local one (localAddM), is a known miss. This test pins the
// misses: when one is fixed, move it to the functions that must have a finding. Both without and with -numeric-taint.
func TestDartGlobalCollectionAliasIsAKnownMiss(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "globalalias")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		if !seen["localLiteralF"] {
			t.Errorf("%v: localLiteralF: no finding: the case has a flow", flags)
		}
		for _, n := range []string{"globalAliasM", "localAddM"} {
			if seen[n] {
				t.Errorf("%v: %s: found: the known miss is fixed, so move it to the flows that must be found", flags, n)
			}
		}
		if seen["globalAliasC"] {
			t.Errorf("%v: globalAliasC: a finding where nothing flows", flags)
		}
	}
}
