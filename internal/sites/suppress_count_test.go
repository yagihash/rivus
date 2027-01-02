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

// A sink whose name the call does not pass is none, so the condition has nothing to take away from it: it is not
// counted as taken away by the condition. The same call with a sink that needs no name is counted.
func TestSinksAtDoesNotCountUnresolvedNamedSink(t *testing.T) {
	fn := &ir.Func{ID: "p.F", Blocks: []ir.Block{{Instrs: []ir.Instr{
		{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: "text/plain"}},
	}}}}
	in := ir.Instr{Op: ir.OpCall, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic}}
	cond := &model.ArgValueCond{Arg: 0, Values: []string{"text/plain"}}
	at := &IRRef{Block: 0, Instr: 1}

	// The name is known to the symbol but this call does not pass it: no sink here.
	known := namedNames{"f": {"body": true}}
	named := model.Sink{Category: "xss", Named: []string{"body"}, Unless: model.Facts{ArgValue: cond}}
	e := &entryEnv{}
	if got := sinksAt(fn, in, false, []model.Sink{named}, ir.TypeCanon{}, known, e, at, "f"); len(got) != 0 {
		t.Fatalf("sinks = %+v, want none", got)
	}
	if got := e.suppressedCounts(); len(got) != 0 {
		t.Fatalf("suppressedCounts = %+v, want none", got)
	}

	plain := model.Sink{Category: "xss", Args: []int{0}, Unless: model.Facts{ArgValue: cond}}
	e = &entryEnv{}
	sinksAt(fn, in, false, []model.Sink{plain}, ir.TypeCanon{}, namedNames{}, e, at, "f")
	if got := e.suppressedCounts(); len(got) != 1 || got[0].Count != 1 {
		t.Fatalf("suppressedCounts = %+v, want one row with count 1", got)
	}
}
