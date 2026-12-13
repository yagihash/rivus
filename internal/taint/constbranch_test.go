package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A branch that a constant decides has no flow through the side that does not run (testdata/go/cases/constbranch): a function
// whose name ends in F has a flow, one that ends in C has none.
func TestConstBranchRunsOneSideOnly(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/constbranch/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, "C") {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range []string{"TrueF", "SwitchF", "ParamF", "VarF"} {
		if !got[n] {
			t.Errorf("%s: the flow is not found (found: %v)", n, names)
		}
	}
}
