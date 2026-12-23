package main

import (
	"regexp"
	"testing"
)

// An object in a field that is declared of a type parameter is read back with its fields, in the project and in a dependency:
// a function that ends in N has the finding, one that ends in C has none (testdata/dart/cases/typeparamfield).
func TestDartTypeParameterField(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "typeparamfield")
	src := fx.read(t, "typeparamfield.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 20 {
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
		if !seen["dependencyCallbackRead"] {
			t.Errorf("%v: dependencyCallbackRead: no finding: the object goes through the generic class of the dependency", flags)
		}
	}
}
