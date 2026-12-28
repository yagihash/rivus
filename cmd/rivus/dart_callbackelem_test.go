package main

import (
	"regexp"
	"strings"
	"testing"
)

// The built-in rows that call a function with the elements of a list or a set give it the element, and those of a map give
// it a key and a value, each from its own cell: a field of the element is read in it, and what a function that is an
// element captured. A case of testdata/dart/cases/callbackelem whose
// name ends in N has the finding, one that ends in C has none.
func TestDartCallbackElements(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "callbackelem")
	lines := strings.Split(fx.read(t, "main.dart"), "\n")
	name := regexp.MustCompile(`^void (\w+[NC])\(`)
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		found := map[int]bool{}
		for _, f := range fx.analyze(t, flags).Findings {
			found[f.Sink.Position.Line] = true
		}
		cases := 0
		for i, l := range lines {
			m := name.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			cases++
			switch want := strings.HasSuffix(m[1], "N"); {
			case want && !found[i+1]:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, m[1])
			case !want && found[i+1]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, m[1])
			}
		}
		if cases < 159 {
			t.Fatalf("only %d cases read from the fixture", cases)
		}
	}
}
