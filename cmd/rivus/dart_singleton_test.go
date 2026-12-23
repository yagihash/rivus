package main

import "testing"

// A singleton that each use takes out again through a static getter, a factory, a static method or a top-level function
// (testdata/dart/cases/singleton) is one object: what is written through what one call hands back is read through what another hands
// back. Each flow function has its finding and the controls (two singletons, a factory that makes a new object each time) have none.
// Both without and with -numeric-taint.
func TestDartSingletonTakenOutAtEachUseIsOneObject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "singleton")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, n := range []string{"getterMethodF", "getterFieldF", "factoryF", "staticMethodF", "lazyF", "twoStepF", "topLevelF", "chainF", "lazyExpressionF", "readSeparateF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		if seen["twoSingletonsC"] || seen["newEachTimeC"] {
			t.Errorf("%v: twoSingletonsC or newEachTimeC: a finding where nothing flows", flags)
		}
	}
}
