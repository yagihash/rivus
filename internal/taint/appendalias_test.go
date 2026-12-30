package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A pointer that a callee appends to a slice of a field of another object is an alias in the caller
// (testdata/go/cases/appendalias). The elements are not told apart, so every finding of it says that it is there by an alias.
func TestAppendAlias(t *testing.T) {
	checkCase(t, "appendalias")
	res, _ := runCaseRules(t, "appendalias", testutil.Rules(t))
	for _, f := range res.Findings {
		if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == "pointer_alias" }) {
			t.Errorf("no pointer_alias note: the sink of line %d", f.Sink.Position.Line)
		}
	}
}
