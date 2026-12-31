package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A copy of a map keeps the fields of its values apart (testdata/dart/cases/mapcopy): a function that ends in F has a
// finding, one that ends in C has none.
func TestDartMapCopyKeepsFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "mapcopy")
	seen := sinkFuncs(fx.analyze(t, nil))
	cases := 0
	for _, m := range regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "mapcopy.dart"), -1) {
		cases++
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
	if cases < 45 {
		t.Errorf("only %d cases read from the fixture", cases)
	}
	// the moves that a user wrote are not left out as the bundled ones are
	seen = sinkFuncs(fx.analyze(t, nil, "-rules", filepath.Join(fx.dir, "usermoves.yaml")))
	for _, fn := range []string{"addAllOtherC", "ofOtherC"} {
		if !seen[fn] {
			t.Errorf("with the user's move: %s: no finding", fn)
		}
	}
}

// A map class of the program that is read as a Map (testdata/dart/cases/mapcopyown) loses nothing.
func TestDartMapCopyOfOwnMap(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "mapcopyown")
	seen := sinkFuncs(fx.analyze(t, nil))
	for _, fn := range []string{"basedOfF", "basedAddAllF", "mixedOfF", "mixedAddAllF"} {
		if !seen[fn] {
			t.Errorf("%s: no finding", fn)
		}
	}
}
