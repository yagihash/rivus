package main

import (
	"regexp"
	"strings"
	"testing"
)

// The elements of a Dart list that a constant index names are told apart (the Index of an index_load and an index_store, from the
// extractor): testdata/dart/cases/elemidx. A function that ends in F has a finding, one that ends in C has none; `take` and
// `takeFirst` are the sinks of the two cases that pass the list to a function. The F cases include the ones that must not be lost:
// an index that is not a constant, a spread, a list that an insert, a remove or a sort changed. Both without and with -numeric-taint.
func TestDartElementIndex(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemidx")
	src := fx.read(t, "elemidx.dart")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1) {
			name := m[1]
			cases++
			switch {
			case name == "passedF":
				name = "take"
			case name == "passedOtherC":
				name = "takeFirst"
			}
			if want := strings.HasSuffix(m[1], "F"); seen[name] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[name], want)
			}
		}
		if cases < 30 {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
}
