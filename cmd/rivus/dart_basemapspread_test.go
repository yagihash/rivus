package main

import (
	"regexp"
	"testing"
)

// A `MapBase` subclass of the code that does not override `values` and a subclass that does: the static type of the spread
// (`{...o}`) and of `o.values` is the base, the value comes from the subclass. The getter of the static type is MapMixin's, which
// has no model, and the finding is still there (not a silent miss; extractor/dart/lib/exprs.dart `_spreadGetter` takes the override
// of a subclass as a candidate). testdata/dart/cases/basemapspread: a function that ends in F has the finding, one that ends in C has
// none. Both without and with -numeric-taint.
func TestDartBaseMapSpread(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "basemapspread")
	src := fx.read(t, "basemapspread.dart")
	cases := regexp.MustCompile(`(?m)^(?:void|Future<void>) (\w+[FC])\(`).FindAllStringSubmatch(src, -1)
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
