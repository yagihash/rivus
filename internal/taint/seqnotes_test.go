package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The three orders that are not followed (testdata/go/cases/seqorder) are an uncertainty of the whole program, in the function
// where they are: a function whose name ends in U has one, one that ends in N has none. The default options are used.
func TestSequenceUncertainties(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	res := prog.engine(st, rules, DefaultOptions()).Run()
	got := map[string][]string{}
	for _, u := range res.Uncertainties {
		if !strings.Contains(u.Func, "seqorder.") {
			continue
		}
		if u.Kind != KindContainerImprecision && u.Kind != KindConcurrency {
			continue
		}
		name := u.Func[strings.LastIndex(u.Func, ".")+1:]
		got[name] = append(got[name], u.Kind)
	}
	want := map[string]string{
		"RangeSliceU": KindContainerImprecision, "RangeArrayPtrU": KindContainerImprecision,
		"DeferLoopU": KindContainerImprecision, "RangeIntU": KindContainerImprecision, "ChanTwoU": KindConcurrency,
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		kinds := got[n]
		if strings.HasSuffix(n, "N") {
			t.Errorf("%s: an uncertainty %v where the order is followed or does not matter", n, kinds)
		}
	}
	for n, k := range want {
		found := false
		for _, g := range got[n] {
			found = found || g == k
		}
		if !found {
			t.Errorf("%s: no %s uncertainty (got: %v)", n, k, got)
		}
	}
	// the flows are the same as before: the uncertainty adds nothing to what is found
	if len(res.Findings) == 0 {
		t.Error("no finding: the cases have flows")
	}
}
