package main

import (
	"regexp"
	"strings"
	"testing"
)

// A Dart object made by a constructor of the project is a cell of its function when nothing else can hold it, so a function that
// overwrites a field of it takes away what was there (testdata/dart/cases/objoverwrite, internal/taint/dartobject.go): a function
// that ends in N has the finding, one that ends in C has none. The N cases are the shapes where something else may hold or write the
// object, or the overwrite is not certain or has not run yet; a shape that the implementation still misses (plainSubN) is pinned as N too. Both without and with -numeric-taint.
func TestDartObjectOverwrite(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "objoverwrite")
	src := fx.read(t, "objoverwrite.dart")
	cases := regexp.MustCompile(`(?m)^(?:  )?(?:void|Future<void>|Stream<int>|Iterable<int>) (\w+[NC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 8 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for f := range seen {
			if _, method, ok := strings.Cut(f, "."); ok {
				seen[method] = true // a case that is a method: its sink is in it
			}
		}
		for _, m := range cases {
			name := m[1]
			switch {
			case name[len(name)-1] == 'N' && !seen[name]:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && seen[name]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
