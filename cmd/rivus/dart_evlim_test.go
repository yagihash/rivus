package main

import (
	"regexp"
	"strings"
	"testing"
)

// testdata/dart/cases/evlim holds the shape of the eventloop program of rivus-bench in which a limit that is read decides whether a
// handler is called (an implicit flow: the sink gets a count that no source has touched). A function whose name ends in F has the
// flow and rivus reports it, one that ends in C has none, one that ends in MissF has the flow and rivus does not report it (the test
// pins that there is no finding, so that a fix shows as a failure to turn into F). A finding is told by the function of its source
// (the sink is the same function for all of them). The ones that are reported are reported by the cut of an access path (see lib.dart),
// not by a model of the implicit flow. With -numeric-taint only: the value is an int.
func TestDartEvLimTable(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "evlim")
	src := fx.read(t, "lib.dart")
	names := regexp.MustCompile(`(?m)^void (\w+)\(`).FindAllStringSubmatch(src, -1)
	if len(names) < 8 {
		t.Fatalf("the case functions were not found: %d", len(names))
	}
	for _, flags := range [][]string{{"-numeric-taint"}} {
		seen := sourceFuncs(fx.analyze(t, flags))
		for _, m := range names {
			n := m[1]
			switch {
			case strings.HasSuffix(n, "MissF"):
				if seen[n] {
					t.Errorf("%v: %s: found now: rename it to ...F", flags, n)
				}
			case strings.HasSuffix(n, "F"):
				if !seen[n] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
				}
			case strings.HasSuffix(n, "C"):
				if seen[n] {
					t.Errorf("%v: %s: a finding where nothing flows", flags, n)
				}
			}
		}
	}
}
