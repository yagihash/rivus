package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// Two results of a function that are two ways to one object it made are one object in the caller
// (testdata/go/cases/resultalias).
func TestResultObjectAlias(t *testing.T) {
	checkCase(t, "resultalias")
	// the stores are not ordered, so a finding through a field that was given another object says that it is by an alias
	res, _ := runCaseRules(t, "resultalias", testutil.Rules(t))
	sink := readExpectations(t, "cases/resultalias").sinks["replaced"][0]
	found := false
	for _, f := range res.Findings {
		if (line{f.Sink.Position.File, f.Sink.Position.Line}) != sink {
			continue
		}
		found = true
		if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias }) {
			t.Errorf("no %s note on the finding through the replaced field: %v", KindPointerAlias, f.Uncertainties)
		}
	}
	if !found {
		t.Errorf("no finding at %v", sink)
	}
}
