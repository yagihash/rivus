package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A closure that is passed to a function of the project which calls it has no assumed_call (coveredByCarried): the
// summary of that function carries the flow. When the analysis of that function is stopped before the call (here the
// budget, the same on any machine), the summary does not have it: the closure keeps its assumed_call, and the flow is
// found with it, not lost with no word of it at the closure.
func TestCarriedClosureKeepsAssumedCallWhenTheCalleeStopped(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/capstop/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	run := func(budget int) *Result {
		o := DefaultOptions()
		o.Budget = budget
		return prog.engine(st, rules, o).Run()
	}
	const sym = "example.com/cases/cases/capstop."
	assumed := func(res *Result) bool {
		for _, u := range res.Uncertainties {
			if u.Kind == KindAssumedCall && u.Symbol == sym+"Stopped$1" {
				return true
			}
		}
		return false
	}
	stopped := func(res *Result, fn string) bool {
		for _, u := range res.Uncertainties {
			if u.Kind == KindDepthLimit && u.Func == sym+fn && strings.HasPrefix(u.Detail, "budget:") {
				return true
			}
		}
		return false
	}

	// the whole analysis: the call in heavyApply binds what the closure captured, and nothing is assumed
	res := run(DefaultOptions().Budget)
	if len(res.Findings) != 1 || assumed(res) || stopped(res, "heavyApply") {
		t.Fatalf("default budget: want one finding and no assumed_call, got %d findings, assumed_call %v", len(res.Findings), assumed(res))
	}

	// heavyApply is stopped before it calls the closure, Stopped is not
	res = run(100)
	if !stopped(res, "heavyApply") || stopped(res, "Stopped") {
		t.Fatalf("budget 100: want heavyApply stopped and Stopped not: the test says nothing")
	}
	if !assumed(res) {
		t.Errorf("budget 100: want the assumed_call of Stopped$1 to stay, got none")
	}
	if len(res.Findings) != 1 {
		t.Fatalf("budget 100: want the flow found (by the assumed_call), got %d findings", len(res.Findings))
	}
	var kinds []string
	for _, u := range res.Findings[0].Uncertainties {
		kinds = append(kinds, u.Kind)
	}
	if !strings.Contains(strings.Join(kinds, ","), KindAssumedCall) {
		t.Errorf("budget 100: want the finding to carry assumed_call, got %v", kinds)
	}
}

// The case holds with the default options (the expectations of capstop.go).
func TestCarriedClosureCase(t *testing.T) { checkCase(t, "capstop") }
