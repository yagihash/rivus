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
		"ChanBranchU": KindConcurrency, "ChanLoopU": KindConcurrency, "ChanRecvLoopU": KindConcurrency,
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

// The search of a function has a limit of steps. Where it is reached, the notes are made without being decided (the side that
// makes a note), and the detail says it was cut; where it is not reached, no detail says so. The limit counts steps, so it
// is the same in every run.
func TestSequenceUncertaintiesLimit(t *testing.T) {
	run := func(limit int) map[string][]string {
		old := seqWorkLimit
		seqWorkLimit = limit
		defer func() { seqWorkLimit = old }()
		prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
		got := map[string][]string{}
		for _, u := range res.Uncertainties {
			if !strings.Contains(u.Func, "seqorder.") || (u.Kind != KindContainerImprecision && u.Kind != KindConcurrency) {
				continue
			}
			name := u.Func[strings.LastIndex(u.Func, ".")+1:]
			got[name] = append(got[name], u.Detail)
		}
		return got
	}
	cutOf := func(ds []string) bool {
		for _, d := range ds {
			if strings.Contains(d, "the search of this function was cut") {
				return true
			}
		}
		return false
	}
	// not reached: no note is cut
	for n, ds := range run(seqWorkLimit) {
		if cutOf(ds) {
			t.Errorf("%s: cut with the default limit", n)
		}
	}
	// reached: the cases that have no note get one, and every note says where it was cut
	got := run(0)
	for _, n := range []string{"RangeOtherN", "RangeAfterN", "ChanOneN", "ChanAfterN", "RangeSliceU", "DeferLoopU", "ChanTwoU"} {
		if !cutOf(got[n]) {
			t.Errorf("%s: no cut note with the limit 0 (got: %v)", n, got[n])
		}
	}
	for n, ds := range got {
		for _, d := range ds {
			if !strings.Contains(d, "cut") {
				t.Errorf("%s: a note without the cut said, with the limit 0: %s", n, d)
			}
		}
	}
}
