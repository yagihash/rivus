package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A parameter that a callee returns in a result after the first, and one that it keeps in a struct inside a struct that it
// returns by pointer, are the same object in the caller (testdata/go/cases/retsecond).
func TestReturnedParamInLaterResult(t *testing.T) {
	checkCase(t, "retsecond")
	// what a later result may or may not be is followed by an alias, and the findings through it say so
	res, _ := runCaseRules(t, "retsecond", testutil.Rules(t))
	sinks := readExpectations(t, "cases/retsecond").sinks
	for _, name := range []string{"ornew", "get", "swapped"} {
		found := false
		for _, f := range res.Findings {
			if (line{f.Sink.Position.File, f.Sink.Position.Line}) != sinks[name][0] {
				continue
			}
			found = true
			if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias }) {
				t.Errorf("%s: no %s note on the finding: %v", name, KindPointerAlias, f.Uncertainties)
			}
		}
		if !found {
			t.Errorf("%s: no finding at %v", name, sinks[name])
		}
	}
}
