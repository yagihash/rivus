package irspill

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// That a call through an interface reaches its one candidate for certain (Callee.Exact) is not in the JSON: the spill
// keeps it, for the analysis to leave out the dynamic_dispatch.
func TestIRSpillKeepsExactCallee(t *testing.T) {
	f := &ir.Func{ID: "p.L", Blocks: []ir.Block{{Instrs: []ir.Instr{
		{Op: ir.OpCall, Callee: &ir.Callee{Kind: ir.CalleeDynamic, Symbol: "(p.I).M", Candidates: []ir.FuncID{"p.T.M"}, Exact: true}},
		{Op: ir.OpCall, Callee: &ir.Callee{Kind: ir.CalleeDynamic, Symbol: "(p.I).M", Candidates: []ir.FuncID{"p.T.M"}}},
	}}}}
	got, _, err := Decode(Encode(nil, f))
	if err != nil {
		t.Fatal(err)
	}
	if a, b := got.Blocks[0].Instrs[0].Callee, got.Blocks[0].Instrs[1].Callee; !a.Exact || b.Exact {
		t.Errorf("exact: %v, %v", a.Exact, b.Exact)
	}
}
