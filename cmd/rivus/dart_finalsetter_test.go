package main

import "testing"

// A final field with a setter of the same name (testdata/dart/cases/finalsetter, the output of the real Dart extractor) used to
// make the extractor define the function A.name= twice, and rivus stopped with exit 1. The extraction and the analysis now
// succeed, and a value given to the setter reaches the body of the explicit setter.
func TestDartFinalFieldSetter(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "finalsetter")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sourceFuncs(fx.analyze(t, flags))
		for _, n := range []string{"viaSuperF", "viaMixinF", "viaMixinImplementsF", "viaMixinOnF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the value reaches the body of the setter", flags, n)
			}
		}
	}
}
