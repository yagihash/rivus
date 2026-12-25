package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A helper calls a boxed function that a global variable holds (only Rust's extractor makes such a call), and gives it
// nothing of its parameter. What the function reads is not known, so the parameter of the helper and of its caller
// cannot be told.
func TestFunctionInAGlobalLeavesParametersUnread(t *testing.T) {
	call := &ir.Callee{Kind: ir.CalleeStatic, Func: "<b as std::ops::Fn>::call", Symbol: "std::ops::Fn::call",
		ValueUnresolvedParams: []int{ir.UnresolvedGlobal}}
	helper := &ir.Func{
		ID: "m::helper", Symbol: "m::helper", Params: []ir.Param{{Name: "s"}},
		Locals: []ir.Local{{Class: ir.ClassString}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
			{Op: ir.OpCall, Callee: call},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	caller := &ir.Func{
		ID: "m::caller", Symbol: "m::caller", Entry: true, Params: []ir.Param{{Name: "s"}},
		Locals: []ir.Local{{Class: ir.ClassString}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
			{Op: ir.OpCall, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: helper.ID, Symbol: string(helper.ID)}},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	prog := &ir.Program{Funcs: []*ir.Func{helper, caller}}
	if err := prog.Validate(); err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := &model.Rules{}
	st := sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules)
	opts := DefaultOptions()
	opts.TrackUnread = true
	eng := New(g, ir.NewStreamTexts(prog), st, rules, opts)
	eng.Run()
	for _, id := range []string{"m::helper", "m::caller"} {
		if got := eng.SummaryOf(g.ByID[id]).Unread(); !slices.Contains(got, 0) {
			t.Errorf("%s: unread parameters %v, want parameter 0 among them", id, got)
		}
	}
}
