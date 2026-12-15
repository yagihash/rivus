package main

import "testing"

// An object put into a collection (a local list or one that a top-level variable holds) by add() and written through another
// handle of the collection (testdata/dart/cases/globalalias) is the same object as the one that was put in: each flow function
// has its finding (the object in the literal of a local list, localLiteralF, always had), and the control, which writes to another
// object, has none. Both without and with -numeric-taint.
func TestDartObjectAddedToACollectionIsTheSameObject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "globalalias")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, n := range []string{"localLiteralF", "localAddF", "globalAliasF", "popF", "popAtF", "popAtIdxF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		for _, n := range []string{"globalAliasC", "popC", "popAtC"} {
			if seen[n] {
				t.Errorf("%v: %s: a finding where nothing flows", flags, n)
			}
		}
	}
}
