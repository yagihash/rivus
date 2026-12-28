package main

import (
	"regexp"
	"testing"
)

// A field of an element that was taken out of a container has what the caller put in the element
// (testdata/dart/cases/elemfield, whose list has an iterator of a dependency): a function whose name ends in F has a
// finding, one that ends in C has none.
func TestDartElementFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemfield")
	got := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "elemfield.dart"), -1) {
		cases++
		if want := m[1][len(m[1])-1] == 'F'; got[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], got[m[1]], want)
		}
	}
	if cases < 18 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
}
