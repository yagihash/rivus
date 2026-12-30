package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// branchSpecReanalyses runs a Rust `fn get(name) { match name { "alpha" => .., _ => .. } }` called with the constant given, and
// says how many analyses (Stats.Reanalyses) the run made.
func branchSpecReanalyses(t *testing.T, args ...ir.Instr) int {
	t.Helper()
	return branchSpecRun(t, args...).Stats.Reanalyses
}

// branchSpecRun is one call of get for each of args, the constant it is given.
func branchSpecRun(t *testing.T, args ...ir.Instr) *Result {
	t.Helper()
	eq := ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{2}, Args: []ir.LocalID{0, 1}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: "std::cmp::PartialEq::eq"}}
	get := &ir.Func{
		ID: "m::get", Symbol: "m::get",
		Locals: make([]ir.Local, 3), Params: []ir.Param{{Name: "name"}},
		Blocks: []ir.Block{
			{ID: 0, Instrs: []ir.Instr{{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
				{Op: ir.OpConst, Dsts: []ir.LocalID{1}, Const: &ir.Const{Kind: ir.ConstString, Value: "alpha"}}, eq},
				Term: ir.Term{Kind: ir.TermBranch, Cond: 2}, Succs: []ir.Edge{{To: 1, Kind: ir.EdgeTrue}, {To: 2, Kind: ir.EdgeFalse}}},
			{ID: 1, Term: ir.Term{Kind: ir.TermReturn}},
			{ID: 2, Term: ir.Term{Kind: ir.TermReturn}},
		},
		Roots: []ir.BlockID{0},
	}
	var calls []ir.Instr
	for _, arg := range args {
		calls = append(calls, arg, ir.Instr{Op: ir.OpCall, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "m::get", Symbol: "m::get"}})
	}
	caller := &ir.Func{
		ID: "m::main", Symbol: "m::main", Entry: true,
		Locals: make([]ir.Local, 1),
		Blocks: []ir.Block{{ID: 0, Instrs: calls, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots:  []ir.BlockID{0},
	}
	prog := &ir.Program{Funcs: []*ir.Func{get, caller}}
	if err := prog.Validate(); err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := &model.Rules{Sinks: map[string][]model.Sink{}}
	st := sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules)
	return New(g, ir.NewStreamTexts(prog), st, rules, DefaultOptions()).Run()
}

// A constant that rules out an arm of the callee has it analysed again with the constant; one that decides nothing (an int
// against the string the callee compares) leaves the general summary, with no analysis of its own.
func TestBranchSpecOnlyWhenAConstantPrunes(t *testing.T) {
	str := ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: "beta"}}
	num := ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstInt, Value: "3"}}
	pruned, kept := branchSpecReanalyses(t, str), branchSpecReanalyses(t, num)
	if pruned != kept+1 {
		t.Errorf("reanalyses: a constant that prunes %d, one that decides nothing %d; want one more for the first", pruned, kept)
	}
}

// The cells of an analysis made with a caller's constant are counted like those of any other: the run that makes one has
// more cells than the run that does not.
func TestBranchSpecCellsAreCounted(t *testing.T) {
	str := ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: "beta"}}
	num := ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstInt, Value: "3"}}
	pruned, kept := branchSpecRun(t, str).Stats, branchSpecRun(t, num).Stats
	if pruned.CellPathsTotal <= kept.CellPathsTotal {
		t.Errorf("cell_paths_total: with the analysis of the constant %d, without %d; want more for the first", pruned.CellPathsTotal, kept.CellPathsTotal)
	}
}

// An analysis is made for each set of arms that the constants leave, not for each constant: names that run the same arm share it.
func TestBranchSpecOncePerArmsThatRun(t *testing.T) {
	name := func(v string) ir.Instr {
		return ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstString, Value: v}}
	}
	one := branchSpecReanalyses(t, name("beta"))
	if same := branchSpecReanalyses(t, name("beta"), name("gamma"), name("delta")); same != one {
		t.Errorf("reanalyses: one name %d, three that take the same arm %d; want the same", one, same)
	}
	if both := branchSpecReanalyses(t, name("beta"), name("alpha")); both != one+1 {
		t.Errorf("reanalyses: one name %d, two that take different arms %d; want one more", one, both)
	}
}
