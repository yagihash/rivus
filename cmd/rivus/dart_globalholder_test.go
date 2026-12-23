package main

import (
	"regexp"
	"testing"
)

// A StreamController or a Completer kept in a top-level variable or a static field is one object for every read of it: a
// function that ends in N has the finding, one that ends in C (another variable is read) has none
// (testdata/dart/cases/globalholder).
func TestDartGlobalAsyncHolder(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "globalholder")
	src := fx.read(t, "globalholder.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) != 13 {
		t.Fatalf("%d cases read from the fixture, want 13", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			name := m[1]
			// the sink is in the callback of the case
			switch found := seen[name+"$1"]; {
			case name[len(name)-1] == 'N' && !found:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && found:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
