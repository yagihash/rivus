package main

import (
	"regexp"
	"strings"
	"testing"
)

// The records of a Dart list that a branch tells apart by a constant in their first field have a cell for each constant
// (internal/taint/keyedelem.go): testdata/dart/cases/keyedelem. A function that ends in F has a finding, one that ends in C has none.
// The F cases include the ones that must not be lost: a key that is not a constant, an element that is added later or is not a
// literal, a loop that does not tell the keys apart. Both without and with -numeric-taint.
func TestDartKeyedElements(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "keyedelem")
	src := fx.read(t, "keyedelem.dart")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1) {
			cases++
			if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
		if cases < 8 {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
}

// A constant index through Object (or Record) reads a record: the cells of the keys are given up, so that the read finds what a keyed
// store wrote (testdata/dart/cases/keyedelem_object; main finds objectIndexF).
func TestDartKeyedElementsObjectIndex(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "keyedelem_object")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, name := range []string{"objectIndexF", "scanF"} {
			if !seen[name] {
				t.Errorf("%v: %s: no finding", flags, name)
			}
		}
	}
}

// A record that an index reads keeps the value: no store is in a cell of a key that such a read could be moved to
// (testdata/dart/cases/keyedelem_record_index).
func TestDartKeyedElementsRecordIndex(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "keyedelem_record_index")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, name := range []string{"fieldF", "indexParamF"} {
			if !seen[name] {
				t.Errorf("%v: %s: no finding", flags, name)
			}
		}
	}
}
