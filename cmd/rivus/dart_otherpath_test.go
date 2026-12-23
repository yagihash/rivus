package main

import (
	"regexp"
	"testing"
)

// A value written by another way to the same object is read from the object: through a field declared of a type parameter,
// through an element of a list or a map that holds a StreamController, and through the sink of a controller. A function that
// ends in N has the finding, one that ends in C (another object, element or controller is read) has none
// (testdata/dart/cases/otherpath).
func TestDartOtherPath(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "otherpath")
	src := fx.read(t, "otherpath.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) != 17 {
		t.Fatalf("%d cases read from the fixture, want 17", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			name := m[1]
			// the sink is in the case itself, or in its callback
			switch found := seen[name] || seen[name+"$1"]; {
			case name[len(name)-1] == 'N' && !found:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && found:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
