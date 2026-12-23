package main

import (
	"regexp"
	"testing"
)

// testdata/dart/cases/spreadelem: a spread copies the elements of the collection one by one, so that a field of an element is
// read after the spread as it is before it. A function whose name ends in F has the finding, one that ends in C has none. Both
// without and with -numeric-taint.
func TestDartSpreadElements(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "spreadelem")
	src := fx.read(t, "spreadelem.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 4 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			name := m[1]
			if name[len(name)-1] == 'C' && seen[name] {
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
			if name[len(name)-1] == 'F' && !seen[name] {
				t.Errorf("%v: %s: no finding (a silent miss): the case has a flow", flags, name)
			}
		}
	}
}
