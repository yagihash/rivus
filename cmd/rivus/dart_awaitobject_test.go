package main

import (
	"regexp"
	"testing"
)

// What goes into a Future or a Completer comes out of `await` with its fields apart, and so does each element of the list of
// Future.wait: a function that ends in F has a finding, one that ends in C (another field is read) has none
// (testdata/dart/cases/awaitobject).
func TestDartAwaitObject(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "awaitobject")
	src := fx.read(t, "lib.dart")
	cases := regexp.MustCompile(`(?m)^Future<void> (\w+[FC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) != 45 {
		t.Fatalf("%d cases read from the fixture, want 45", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
		for _, m := range cases {
			name := m[1]
			// the sink of a `then` case is in its callback
			switch found := seen[name] || seen[name+"$1"]; {
			case name[len(name)-1] == 'F' && !found:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && found:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
