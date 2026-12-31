package main

import (
	"regexp"
	"strings"
	"testing"
)

// `'$x'` makes a string that holds, as a whole, what x holds in its elements, entries and fields, so that a function that
// takes the string apart still has it: testdata/dart/cases/interpcontainer. A function that ends in F has a finding, one
// that ends in C has none.
func TestDartInterpolationOfContainer(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "interpcontainer")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*[FC])\(`).FindAllStringSubmatch(fx.read(t, "interpcontainer.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases != 12 {
		t.Errorf("%d cases read from the fixture, want 12", cases)
	}
}
