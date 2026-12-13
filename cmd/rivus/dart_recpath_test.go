package main

import (
	"regexp"
	"testing"
)

// A record or an object that goes through a function that returns its parameter keeps the field that holds the source: a function
// that ends in N has the finding, one that ends in C has none (testdata/dart/cases/recpath).
func TestDartRecordPathThroughCall(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "recpath")
	src := fx.read(t, "recpath.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			name := m[1]
			switch {
			case name[len(name)-1] == 'N' && !seen[name]:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && seen[name]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
