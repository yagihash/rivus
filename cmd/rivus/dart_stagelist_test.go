package main

import (
	"regexp"
	"strings"
	"testing"
)

// testdata/dart/cases/stagelist holds a Pipe that keeps a list of stages (closures) in a field, in the shapes that are followed and
// in the ones that are not yet. A function whose name ends in F has a flow that is found, one that ends in C has none, one that
// ends in MissF has a flow that rivus does not find (a known miss: the test pins that there is no finding, so that a fix shows as
// a failure to turn into F). Without -numeric-taint and with it.
func TestDartStageListPipe(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "stagelist")
	src := fx.read(t, "lib.dart")
	names := regexp.MustCompile(`(?m)^void (\w+)\(`).FindAllStringSubmatch(src, -1)
	// A case that does not follow the naming (a name that ends in none of F, C, MissF) is not looked at by the switch below, and
	// would pass unchecked: it is a failure here, so that whoever adds a case names it by what it is. sink and applyAll are the
	// helpers that are not cases.
	var flows, quiet int
	for _, m := range names {
		switch n := m[1]; {
		case n == "sink" || n == "applyAll":
		case strings.HasSuffix(n, "F"): // F and MissF
			flows++
		case strings.HasSuffix(n, "C"):
			quiet++
		default:
			t.Errorf("%s: the name ends in none of F, C, MissF: the case would not be checked", n)
		}
	}
	if flows == 0 || quiet == 0 {
		t.Fatalf("the fixture has %d cases with a flow and %d without: the names were not read", flows, quiet)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		seen := sinkFuncs(fx.analyze(t, flags))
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
