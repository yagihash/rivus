package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A pointer that a callee returns out of an element of its parameter is an alias in the caller (testdata/go/cases/elemret).
func TestElemRetAlias(t *testing.T) { checkCase(t, "elemret") }

// The same for what a callee received from a channel (testdata/go/cases/chanret).
func TestChanRetAlias(t *testing.T) { checkCase(t, "chanret") }

// Which element a callee returned is not told, so every finding through such a result says so: none of them, the one
// at another element included, is without a note.
func TestElemRetAliasNoted(t *testing.T) {
	for _, name := range []string{"elemret", "elemiface", "chanret"} {
		res, _ := runCaseRules(t, name, testutil.Rules(t))
		if len(res.Findings) == 0 {
			t.Fatalf("%s: no findings", name)
		}
		for _, f := range res.Findings {
			if len(f.Uncertainties) == 0 {
				t.Errorf("finding without a note: %v -> %v", f.Source.Position, f.Sink.Position)
			}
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

// The same where the returned element is an interface value, written through a method of it (testdata/go/cases/elemiface).
func TestElemRetAliasIface(t *testing.T) { checkCase(t, "elemiface") }

// Which element was returned matters only for what is reached through the element (testdata/go/cases/elemifaceexact).
func TestElemRetAliasIfaceNoteOnElementOnly(t *testing.T) {
	checkCase(t, "elemifaceexact")
	res, _ := runCaseRules(t, "elemifaceexact", testutil.Rules(t))
	sinks := readExpectations(t, "cases/elemifaceexact").sinks
	for _, f := range res.Findings {
		noted := slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindContainerImprecision })
		if want := f.Sink.Position.Line == sinks["element"][0].n || f.Sink.Position.Line == sinks["pointer"][0].n; noted != want {
			t.Errorf("%v -> %v: container note %v, want %v", f.Source.Position, f.Sink.Position, noted, want)
		}
	}
}

// The same where the callee returns a field of its copy of the element it looked for (testdata/go/cases/elemifacefind).
func TestElemRetAliasIfaceCopy(t *testing.T) { checkCase(t, "elemifacefind") }
