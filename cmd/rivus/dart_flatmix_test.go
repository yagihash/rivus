package main

import "testing"

// RIVUS_FLAT_MIX_ONLY=1 (taint.Options.FlatMixOnly): a spread of a list of records keeps the fields of the elements apart in Dart
// as it does in Go, so the two reads of another field of copyList's result are no longer reported, and the read of the field that
// is tainted still is. The `add` call is a model, which this experiment does not touch. Not parallel: it sets the environment.
func TestDartFlatShapeMixOnly(t *testing.T) {
	t.Setenv("RIVUS_FLAT_MIX_ONLY", "1")
	fx := dartFixture(t, "flatshape")
	seen := sinkFuncs(fx.analyze(t, nil))
	want := map[string]bool{"copyListF": true, "copyListIndexFpC": false, "copyListForFpC": false, "copyFinalF": true, "copyFinalIndexFpC": false, "addForFpC": true, "directC": false}
	for name, w := range want {
		if seen[name] != w {
			t.Errorf("%s: finding = %v, want %v", name, seen[name], w)
		}
	}
}
