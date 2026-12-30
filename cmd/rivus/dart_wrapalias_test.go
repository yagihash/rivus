package main

import (
	"regexp"
	"testing"
)

// What a callee wraps in an object of its own and keeps in a list or a field of another object, or in what it returns, is the
// same object when it is written through the wrapper (internal/taint/aliaswrapped.go; testdata/dart/cases/wrapalias: a function
// whose name ends in F has a flow, one that ends in C has none). Both without and with -numeric-taint.
func TestDartWrappedObjectsAreTheSameObject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "wrapalias")
	cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "wrap.dart"), -1)
	if len(cases) < 12 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, c := range cases {
			name := c[1]
			if want := name[len(name)-1] == 'F'; seen[name] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, name, seen[name], want)
			}
		}
	}
}
