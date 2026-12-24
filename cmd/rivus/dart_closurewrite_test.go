package main

import (
	"regexp"
	"strings"
	"testing"
)

// A closure that writes a field of an object of its maker writes it too when it is passed as an argument and called
// there (testdata/dart/cases/closurewrite). A function that ends in F has a finding,
// one that ends in C has none, one that ends in M has a flow that is not found yet (when it is, rename it to end in F), one that ends
// in X has none and is reported for now (when it is not, rename it to end in C). Both without and with -numeric-taint.
func TestDartClosureWrite(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "closurewrite")
	src := fx.read(t, "closurewrite.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[FCMX])\(\)`).FindAllStringSubmatch(src, -1)
	if len(cases) < 5 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			if want := strings.HasSuffix(m[1], "F") || strings.HasSuffix(m[1], "X"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
	}
}
