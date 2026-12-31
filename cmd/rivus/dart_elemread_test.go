package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A member that hands out an element of a collection, or copies its elements, keeps the fields of the elements apart
// (testdata/dart/cases/elemread): a function that ends in F has a finding, one that ends in C has none.
func TestDartElementReadKeepsFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemread")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "elemread.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 170 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
	// the moves that a user wrote are not left out as the bundled ones are
	seen = sinkFuncs(fx.analyze(t, nil, "-rules", filepath.Join(fx.dir, "usermoves.yaml")))
	for _, fn := range []string{"firstOtherC", "listOfOtherC"} {
		if !seen[fn] {
			t.Errorf("with the user's move: %s: no finding", fn)
		}
	}
}

// Where a class of the program may be the collection, the model's move stays.
func TestDartElementReadOfOwnIterable(t *testing.T) {
	t.Parallel()
	for fixture, funcs := range map[string][]string{
		"elemreadown": {"ownFirstF", "ownToListF", "ownOfF", "ownMapF", "overriddenMapF"},
		// read through Iterable, which has no `[]`
		"elemreadlist": {"listFirstF", "listToListF", "listOfF", "listOrNullF", "mixedLastF"},
	} {
		seen := sinkFuncs(dartFixture(t, fixture).analyze(t, nil))
		for _, fn := range funcs {
			if !seen[fn] {
				t.Errorf("%s: no finding", fn)
			}
		}
	}
}

// What the function given to `map` or `generate` returns is an element of the result.
func TestDartMappedElementsKeepFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "elemmapped")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "elemmapped.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 30 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
	// a row of calls that a user wrote takes the place of the bundled one and is applied as written: what the function
	// returns is the result itself, which a loop does not read
	seen = sinkFuncs(fx.analyze(t, nil, "-rules", filepath.Join(fx.dir, "usermoves.yaml")))
	if seen["forMapF"] || !seen["wholeF"] {
		t.Errorf("with the user's row: forMapF = %v (want false), wholeF = %v (want true)", seen["forMapF"], seen["wholeF"])
	}
}
