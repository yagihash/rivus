package main

import (
	"regexp"
	"strings"
	"testing"
)

// What `await` gives has the type of the expression, so that the object it is keeps its fields when it is put straight into a
// field or an element (testdata/dart/cases/awaitstore). A case is a function named ...F (a flow that is found) or ...C (none:
// another field is read).
func TestDartAwaitResultPutStraightIntoAPlace(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "awaitstore")
	names := regexp.MustCompile(`(?m)^Future<void> (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "await.dart"), -1)
	if len(names) < 20 {
		t.Fatalf("only %d cases read from the fixture", len(names))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sourceFuncs(fx.analyze(t, flags))
		for _, m := range names {
			n := m[1]
			if want := strings.HasSuffix(n, "F"); seen[n] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, n, seen[n], want)
			}
		}
	}
}
