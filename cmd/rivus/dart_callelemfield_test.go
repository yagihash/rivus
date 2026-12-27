package main

import (
	"regexp"
	"strings"
	"testing"
)

// A row of calls that hands an element to a function reads and writes the fields of the object as a loop over the list does:
// testdata/dart/cases/callelemfield. A function that ends in F has a finding, one that ends in C has none, but for the lists
// that add() filled: add puts the whole object into the element cell, so another field of it is read as tainted, by a loop as by
// forEach (the same answer is what is checked).
func TestDartCallRowElementFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "callelemfield")
	seen := map[string]bool{}
	for name := range sinkFuncs(fx.analyze(t, nil)) {
		name, _, _ = strings.Cut(name, "$") // the sink of a closure is in the closure
		seen[name] = true
	}
	// reported although the field is another one
	addLosesFields := map[string]bool{"addedMReadOtherC": true, "addedMWriteOtherC": true, "addedLReadOtherC": true, "addedLWriteOtherC": true}
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "callelemfield.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F") || addLosesFields[m[1]]; seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases != 24 {
		t.Errorf("%d cases read from the fixture, want 24", cases)
	}
}
