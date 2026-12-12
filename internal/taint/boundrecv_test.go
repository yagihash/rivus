package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A function value (a method value, a closure) that writes to the object it captured: the write is read from the original variable,
// where the value is called in the function that made it, in the one it was passed to, or in the one that got it back
// (testdata/go/cases/boundrecv: a function whose name ends in F has the flow, one that ends in C has none).
func TestWriteThroughCapturedObjectIsReadFromTheOriginal(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/boundrecv/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	found := map[string]bool{}
	for _, f := range res.Findings {
		found[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
	}
	var names []string
	for n := range found {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, "C") {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range []string{"SameF", "ArgF", "RetF", "RetClosureF", "RetTwiceF", "RetFieldF", "HolderF", "SliceF", "TableF"} {
		if !found[n] {
			t.Errorf("%s: no finding (found: %v)", n, names)
		}
	}
	// false positives that the approximation gives (the name ends in FP): when one is fixed, rename it to end in C
	for _, n := range []string{"SharedStepFP"} {
		if !found[n] {
			t.Errorf("%s: no finding: the case is a known false positive; if it is fixed, rename it to end in C (found: %v)", n, names)
		}
	}
}
