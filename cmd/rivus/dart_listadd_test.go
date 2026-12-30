package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The fields of an object that List.add puts in a list stay apart, and the uses of the list that name no field (join, toString,
// jsonEncode, the element or the list as a whole) keep their findings: testdata/dart/cases/listadd. A function that
// ends in F has a finding, one that ends in C has none; a helper's name starts with `_`.
func TestDartListAddKeepsFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "listadd")
	src := fx.read(t, "listadd.dart")
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*[FC])\(`).FindAllStringSubmatch(src, -1) {
			cases++
			if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
		if cases < 30 {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
	// the move that a user wrote is not left out as the bundled one is
	if seen := sinkFuncs(fx.analyze(t, nil, "-rules", filepath.Join(fx.dir, "usermoves.yaml"))); !seen["forOtherC"] {
		t.Errorf("with the user's move: forOtherC: no finding")
	}
}

// Where a class or an extension type of the program that is a List may be the receiver of `add`, the model's move of the whole
// stays: a class that declares `add`, one that inherits it and declares only the members that read and write the elements, and
// an extension type, which reads them from the list that it wraps.
func TestDartListAddOfOwnList(t *testing.T) {
	t.Parallel()
	for dir, fns := range map[string][]string{
		"listaddown":     {"swappedF"},
		"listaddinherit": {"ownHelperF"},
		"listaddexttype": {"extFieldF", "extMemberF", "extThisF", "extHelperF"},
	} {
		seen := sinkFuncs(dartFixture(t, dir).analyze(t, nil))
		for _, fn := range fns {
			if !seen[fn] {
				t.Errorf("%s: %s: no finding", dir, fn)
			}
		}
	}
}
