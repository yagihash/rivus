package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A pipeline built by a fold over a list of decorators (testdata/go/cases/foldpipe) is analysed within a small share of the work
// limit: the closure that the fold returns captures the next one, and the paths of what it captured used to be one for each
// sequence of the decorators, so the analysis of the fold alone stopped at the limit of a larger program (the incomplete
// analysis of exit 4). The flow through the label of the first pipeline is found with the limit set low.
func TestFoldOfDecoratorsStaysWithinTheBudget(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/foldpipe/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	o := DefaultOptions()
	o.Budget = 20000 // about a third of what the fold took before
	res := prog.engine(st, rules, o).Run()
	if res.Stats.BudgetExhausted != 0 {
		t.Errorf("%d functions stopped at the work limit; the largest analysis added %d elements", res.Stats.BudgetExhausted, res.Stats.AddsMaxSingleRun)
	}
	if len(res.Findings) != 1 {
		t.Errorf("want the one finding of the label, got %d", len(res.Findings))
	}
}

// The case holds with the default options (the expectations of foldpipe.go).
func TestFoldPipeCase(t *testing.T) { checkCase(t, "foldpipe") }
