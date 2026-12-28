package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// runRecheckCase analyses the shapes of testdata/go/cases/recheck with the depth limit at 2, at which each of them is
// reported with a note that the value was spread.
func runRecheckCase(t *testing.T) (*Engine, map[string]*Finding) {
	t.Helper()
	prog := loadIR(t, testutil.Testdata(), "./cases/recheck")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	opts := DefaultOptions()
	opts.K = 2
	eng := prog.engine(prog.sites(rules), rules, opts)
	out := map[string]*Finding{}
	for _, f := range eng.Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		if out[name] != nil {
			t.Fatalf("two findings from %s", name)
		}
		out[name] = f
	}
	return eng, out
}

// marked says whether the finding has a note that the value was spread over a whole struct.
func marked(f *Finding) bool {
	return slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool {
		return u.Kind == KindAccessPathTruncated || u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "out_widened:")
	})
}

func TestRecheckTellsTheObjectAndThePathApart(t *testing.T) {
	eng, findings := runRecheckCase(t)
	want := map[string]recheckReason{
		"RealDepth3": "", "RealDepth4": "", "RealDepth5": "", "RealNew3": "", "RealNew4": "", "RealNew5": "",
		"RealList": "", "RealClient": "", "RealConcat": "", "RealWideList": "", "RealTwoPaths": "",
		"UnsureErrAddr": recheckOtherObject, "UnsureErrAll": recheckOtherObject, "UnsureReader": recheckOtherObject,
		"UnsureLiteral": recheckOtherObject, "UnsureCopy": recheckOtherObject, "UnsureListOfApps": recheckOtherObject,
		"UnsureTwoObjects": recheckOtherObject, "UnsureOverwritten": recheckOtherObject,
		"UnsureRepeated": recheckTypeRepeated,
	}
	if len(findings) != len(want) {
		t.Errorf("%d findings, want %d", len(findings), len(want))
	}
	for name, reason := range want {
		f := findings[name]
		if f == nil {
			t.Errorf("%s: no finding", name)
			continue
		}
		if !marked(f) {
			t.Errorf("%s: the finding has no note of a spread value", name)
		}
		got := eng.recheck(f)
		if got.reaches != (reason == "") || got.reason != reason {
			t.Errorf("%s: reaches %v, reason %q (%s); want reason %q", name, got.reaches, got.reason, got.detail, reason)
		}
		if got.reaches && !slices.Equal(got.labels, []string{"user_input"}) {
			t.Errorf("%s: labels %v", name, got.labels)
		}
		if again := eng.recheck(f); again.reaches != got.reaches || again.reason != got.reason || again.instrs != got.instrs {
			t.Errorf("%s: a second walk answers %+v, the first %+v", name, again, got)
		}
	}
}

func TestRecheckGivesUpOverTheBudget(t *testing.T) {
	eng, findings := runRecheckCase(t)
	f := findings["RealDepth5"]
	need := eng.recheck(f).instrs
	if got := eng.recheckWith(f, need); !got.reaches {
		t.Errorf("with a budget of %d: %+v", need, got)
	}
	if got := eng.recheckWith(f, need-1); got.reaches || got.reason != recheckOverBudget {
		t.Errorf("with a budget of %d: %+v", need-1, got)
	}
}
