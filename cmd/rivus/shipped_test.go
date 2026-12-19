package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

// shippedSets is every rule set that rivus ships: the engine's built-in ones and every pack, whether or not a project's
// dependencies load it. The tests that hold each shipped row to the zoo read these.
func shippedSets(t testing.TB) []*model.RuleSet {
	t.Helper()
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	ps, err := packs.AllSets()
	if err != nil {
		t.Fatal(err)
	}
	return append(sets, ps...)
}
