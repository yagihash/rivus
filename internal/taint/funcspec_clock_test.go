package taint

import (
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
)

// A second analysis (funcspec's, here) that the clock stopped is said twice, the same: func_timeouts in the stats and an
// uncertainty for the function. A run with a quiet clock says neither.
func TestClockStopOfASpecAnalysisIsStatedAsAnUncertainty(t *testing.T) {
	str := ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: "beta"}}
	timeouts := func(r *Result) (n int) {
		for _, u := range r.Uncertainties {
			if u.Kind == KindDepthLimit && u.Func == "m::get" && len(u.Detail) >= 13 && u.Detail[:13] == "func_timeout:" {
				n++
			}
		}
		return n
	}
	quiet := branchSpecRun(t, str)
	if quiet.Stats.FuncTimeouts != 0 || timeouts(quiet) != 0 || quiet.Stats.LoadDependent {
		t.Fatalf("a quiet run says a clock stop: %+v", quiet.Stats)
	}
	secondAnalysisTimeout.Store(int64(time.Nanosecond))
	defer secondAnalysisTimeout.Store(0)
	r := branchSpecRun(t, str)
	if r.Stats.FuncTimeouts != 1 || !r.Stats.LoadDependent {
		t.Fatalf("func_timeouts=%d load_dependent=%v, want 1, true: the spec analysis did not stop on the clock", r.Stats.FuncTimeouts, r.Stats.LoadDependent)
	}
	if n := timeouts(r); n != r.Stats.FuncTimeouts {
		t.Errorf("%d func_timeout uncertainties for m::get, stats count %d", n, r.Stats.FuncTimeouts)
	}
}
