package main

import (
	"regexp"
	"testing"
)

// A record or an object that goes through a function that returns its parameter keeps the field that holds the source: a function
// that ends in N has the finding, one that ends in C has none (testdata/dart/cases/recpath). The C functions in knownFalse have a
// finding today (a false positive: the path of the field is lost where the summary of the function is applied); when that is fixed
// the case fails, and the entry is to be removed.
func TestDartRecordPathThroughCall(t *testing.T) {
	t.Parallel()
	knownFalse := map[string]bool{"recOtherC": true, "mutOtherC": true}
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
			case name[len(name)-1] == 'C' && knownFalse[name] && !seen[name]:
				t.Errorf("%v: %s: fixed: remove it from knownFalse", flags, name)
			case name[len(name)-1] == 'C' && !knownFalse[name] && seen[name]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
