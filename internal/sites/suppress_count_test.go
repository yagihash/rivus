package sites

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Two calls of one function that have no position (synthesized) are two sinks taken away, not one; the same call asked
// twice (by several symbols) is one.
func TestSuppressedCountsKeepsPositionlessCallsApart(t *testing.T) {
	e := &entryEnv{}
	fn := &ir.Func{ID: "p.F"}
	s := model.Sink{Category: "xss"}
	e.suppress(fn, &IRRef{Block: 0, Instr: 1}, ir.Instr{}, s, "arg_value")
	e.suppress(fn, &IRRef{Block: 0, Instr: 2}, ir.Instr{}, s, "arg_value")
	e.suppress(fn, &IRRef{Block: 0, Instr: 2}, ir.Instr{}, s, "arg_value")
	got := e.suppressedCounts()
	if len(got) != 1 || got[0].Count != 2 {
		t.Fatalf("suppressedCounts = %+v, want one row with count 2", got)
	}
}
