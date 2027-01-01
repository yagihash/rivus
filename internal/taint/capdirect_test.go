package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The flows through closures called where they are made (and through those that also leave the function) are all found.
func TestClosureCalledWhereMadeCase(t *testing.T) { checkCase(t, "capdirect") }

// A closure that is only called where it is made gets no copy of what it captured: Many, whose six deferred closures each
// capture the same filled struct, is analysed within a work limit that one copy for each closure goes past.
func TestClosureCalledWhereMadeIsNotFilled(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/capdirect/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	o := DefaultOptions()
	o.Budget = 100
	res := prog.engine(st, rules, o).Run()
	t.Logf("largest analysis: %d elements", res.Stats.AddsMaxSingleRun)
	if res.Stats.BudgetExhausted != 0 {
		t.Errorf("%d functions stopped at the work limit; the largest analysis added %d elements", res.Stats.BudgetExhausted, res.Stats.AddsMaxSingleRun)
	}
}
