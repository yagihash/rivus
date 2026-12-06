package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The three orders that are not followed (testdata/go/cases/seqorder) are told only on the path: the finding's own
// uncertainties carry container_element_imprecision or concurrency where the flow goes through them, and the uncertainties
// of the whole program carry no note made from the shape of a function alone. The default options are used.
func TestSequenceUncertainties(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/seqorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	got := map[string][]string{}
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Func, "seqorder.") {
			continue
		}
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		for _, u := range f.Uncertainties {
			if u.Kind == KindContainerImprecision || u.Kind == KindConcurrency {
				got[name] = append(got[name], u.Kind)
			}
		}
	}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Func, "seqorder.") && (strings.HasPrefix(u.Detail, "range_write:") ||
			strings.HasPrefix(u.Detail, "defer_in_loop:") || strings.HasPrefix(u.Detail, "channel_order:")) {
			t.Errorf("%s: a note of the whole program made from the shape of the function: %s", u.Func, u.Detail)
		}
	}
	// the notes on the path are made by the reads, the writes and the channel operations on it, not by the shape of the function,
	// so a flow that goes through one of the shapes has the note, and so does an N flow that reads an element or a channel. What
	// the N cases pin is the list of the whole program (above): it holds nothing for them either.
	want := map[string]string{
		"RangeSliceU": KindContainerImprecision, "RangeArrayPtrU": KindContainerImprecision,
		"ChanTwoU": KindConcurrency, "ChanBranchU": KindConcurrency, "ChanLoopU": KindConcurrency, "ChanRecvLoopU": KindConcurrency,
	}
	for n, k := range want {
		found := false
		for _, g := range got[n] {
			found = found || g == k
		}
		if !found {
			t.Errorf("%s: no %s note on the finding (got: %v)", n, k, got[n])
		}
	}
	// DeferLoopU has no sink and RangeIntU is a number (taint of numbers is off by default): no finding, so nothing to carry a note
	for _, n := range []string{"DeferLoopU", "RangeIntU"} {
		if len(got[n]) != 0 {
			t.Errorf("%s: a note on a finding where the case has no flow: %v", n, got[n])
		}
	}
	if len(res.Findings) == 0 {
		t.Error("no finding: the cases have flows")
	}
}
