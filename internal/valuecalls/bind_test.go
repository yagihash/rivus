package valuecalls

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// bindProgram: main calls a function value that the extractor's call graph (by the type) says may be A, B, C or D. main
// makes A (capturing a value) once, B (capturing nothing), and C twice; D is made in another function (other).
func bindProgram() *ir.Program {
	capture := ir.Local{Class: ir.ClassStruct}
	main := &ir.Func{
		ID:     "main",
		Params: []ir.Param{{Name: "f", Class: ir.ClassFunc}},
		Locals: []ir.Local{{Class: ir.ClassFunc}, capture, {Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassStruct}, {Class: ir.ClassFunc}},
		Blocks: []ir.Block{{
			Instrs: []ir.Instr{
				{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{2}, Func: "A", Args: []ir.LocalID{1}},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{3}, Func: "B"},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{4}, Func: "C", Args: []ir.LocalID{1}},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{5}, Func: "C", Args: []ir.LocalID{1}},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{7}, Func: "E", Args: []ir.LocalID{1}},
				{Op: ir.OpCall, Dsts: []ir.LocalID{6}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeValue, Candidates: []ir.FuncID{"A", "B", "C", "D", "E"}}},
			},
			Term: ir.Term{Kind: ir.TermReturn},
		}},
		Roots: []ir.BlockID{0},
		Entry: true,
	}
	other := &ir.Func{
		ID:     "other",
		Locals: []ir.Local{capture, {Class: ir.ClassFunc}},
		Blocks: []ir.Block{{
			Instrs: []ir.Instr{
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: "D", Args: []ir.LocalID{0}},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: "E", Args: []ir.LocalID{0}},
			},
			Term: ir.Term{Kind: ir.TermReturn},
		}},
		Roots: []ir.BlockID{0},
		Entry: true,
	}
	return &ir.Program{Funcs: []*ir.Func{main, other, fnLeaf("A"), fnLeaf("B"), fnLeaf("C"), fnLeaf("D"), fnLeaf("E")}}
}

// The candidates that the call graph names by the type are bound to the make_closure of the function that calls, when it
// made the closure at one place and the closure captured something: the values it captured are that function's.
func TestExtractorCandidatesAreBoundToTheClosureMadeHere(t *testing.T) {
	prog := bindProgram()
	Resolve(ir.MemSource(prog))
	call := prog.Funcs[0].Blocks[0].Instrs[6]
	got := map[ir.FuncID]*ir.Binding{}
	for _, c := range call.Callee.ValueCands {
		got[c.ID] = c.Bind
	}
	if len(got) != 5 {
		t.Fatalf("want the 5 candidates of the call graph, got %v", call.Callee.ValueCands)
	}
	if b := got["A"]; b == nil || b.Block != 0 || b.Instr != 1 {
		t.Errorf("A is made once here and captures a value: want the binding of block 0 instr 1, got %v", b)
	}
	for _, id := range []ir.FuncID{"B", "C", "D", "E"} {
		if got[id] != nil {
			t.Errorf("%s: want no binding (it captures nothing, is made at two places, is made in another function, or in this one and another), got %v", id, got[id])
		}
	}
}
