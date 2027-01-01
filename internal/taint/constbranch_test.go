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
	checkSides(t, "constbranch", "FalseC", "FalseElseC", "SwitchC", "DeadArmC", "TrueF", "SwitchF", "ParamF", "VarF")
}

// checkSides runs testdata/go/cases/name and wants a finding of a function whose name ends in F and none of one that ends in
// C. The finding is that of the function where the sink is, or of the function of the source: the sinks may be in a helper.
func checkSides(t *testing.T, name string, cases ...string) {
	t.Helper()
	prog := loadIR(t, testutil.Testdata(), "./cases/"+name+"/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		got[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range cases {
		if strings.HasSuffix(n, "C") && got[n] {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
		if strings.HasSuffix(n, "F") && !got[n] {
			t.Errorf("%s: the flow is not found (found: %v)", n, names)
		}
	}
}
