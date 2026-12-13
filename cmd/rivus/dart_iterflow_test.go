package main

import (
	"regexp"
	"strings"
	"testing"
)

// The flow through the Iterable methods whose model says that `args` flows to the result (testdata/dart/cases/iterflow): `followedBy`,
// and `expand`, `fold` and `reduce` where the callback is a function value that is not known. A case is a function named ...F (a flow
// that is found) or ...C (none). A flow through a callback that is not known is kept and says that the call was assumed.
func TestDartIterableArgsFlow(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "iterflow")
	names := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(fx.read(t, "iter.dart"), -1)
	if len(names) < 10 {
		t.Fatalf("only %d cases read from the fixture", len(names))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		seen := sourceFuncs(rep)
		assumed := map[string]bool{}
		for _, f := range rep.Findings {
			n := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
			for _, u := range f.Uncertainties {
				if u.Kind == "assumed_call" {
					assumed[n] = true
				}
			}
		}
		for _, m := range names {
			n := m[1]
			if want := strings.HasSuffix(n, "F"); seen[n] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, n, seen[n], want)
			}
			// the callback of a case is known unless its name says otherwise; the initial value of `fold` does not go through it
			if want := strings.Contains(n, "Unknown") && !strings.Contains(n, "Init"); assumed[n] != want {
				t.Errorf("%v: %s: assumed_call = %v, want %v", flags, n, assumed[n], want)
			}
		}
	}
}
