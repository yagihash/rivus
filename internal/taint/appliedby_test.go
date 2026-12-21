package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The calls that apply a closure are the ones that bind what it captured or that it is passed to, never the place where it is
// made. A closure that is applied where it is made (assumed_call: the function that calls it was stopped) has none.
func TestAppliedByIsTheCallThatRunsTheClosure(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/capstop/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	const pkg = "example.com/cases/cases/capstop."
	run := func(budget int) (made, calledIn []string) {
		o := DefaultOptions()
		o.Budget = budget
		eng := prog.engine(st, rules, o)
		eng.Run()
		for mk, calls := range eng.AppliedBy() {
			if mk.Block.Func.ID != pkg+"Stopped" {
				continue
			}
			made = append(made, mk.Block.Func.ID)
			for _, c := range calls {
				calledIn = append(calledIn, c.Block.Func.ID)
			}
		}
		return
	}
	made, calledIn := run(DefaultOptions().Budget)
	if len(made) != 1 || len(calledIn) != 1 || calledIn[0] != pkg+"heavyApply" {
		t.Errorf("default budget: want the closure made in Stopped applied by the call in heavyApply, got made %v, called in %v", made, calledIn)
	}
	if made, _ := run(100); len(made) != 0 {
		t.Errorf("budget 100: the closure is applied where it is made, want no call, got a record for %v", made)
	}
}
