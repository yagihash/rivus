package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A pointer that a callee returns out of an element of its parameter is an alias in the caller (testdata/go/cases/elemret).
func TestElemRetAlias(t *testing.T) { checkCase(t, "elemret") }

// Which element a callee returned is not told, so every finding through such a result says so: none of them, the one
// at another element included, is without a note.
func TestElemRetAliasNoted(t *testing.T) {
	res, _ := runCaseRules(t, "elemret", testutil.Rules(t))
	if len(res.Findings) == 0 {
		t.Fatal("no findings")
	}
	for _, f := range res.Findings {
		if len(f.Uncertainties) == 0 {
			t.Errorf("finding without a note: %v -> %v", f.Source.Position, f.Sink.Position)
		}
	}
}

// A full summary leaves the element entries out first, so they push out no alias that was said before, and says
// that it left one out (testdata/go/cases/elemretlimit).
func TestElemRetAliasCutFirst(t *testing.T) {
	checkCase(t, "elemretlimit")
	res, _ := runCaseRules(t, "elemretlimit", testutil.Rules(t))
	if !slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool { return strings.Contains(u.Detail, "alias_limit") }) {
		t.Error("no alias_limit record")
	}
}
