package valuecalls

import (
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// fieldProgram has a function that makes an object, writes the closures A and B to it with the instructions in writes
// (local 0 is the object, local 1 is A, local 2 is B), reads with read (into local 3) and calls what it read.
func fieldProgram(writes, read []ir.Instr, extra ...ir.Instr) *ir.Program {
	instrs := []ir.Instr{
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{0}, Type: "T"},
		{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: "A"},
		{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{2}, Func: "B"},
	}
	instrs = append(instrs, writes...)
	instrs = append(instrs, read...)
	instrs = append(instrs, extra...)
	instrs = append(instrs, ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{4}, Args: []ir.LocalID{3}, Callee: &ir.Callee{Kind: ir.CalleeValue}})
	main := &ir.Func{
		ID: "main",
		Locals: []ir.Local{
			{Class: ir.ClassStruct}, {Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassStruct},
			{Class: ir.ClassNumber}, {Class: ir.ClassNumber},
		},
		Blocks: []ir.Block{{Instrs: instrs, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots:  []ir.BlockID{0},
		Entry:  true,
	}
	return &ir.Program{Funcs: []*ir.Func{main, fnLeaf("A"), fnLeaf("B")}}
}

// calleesOf are the candidates of the last call of main, and whether the call says it has more.
func calleesOf(prog *ir.Program) ([]string, bool) {
	ins := prog.Funcs[0].Blocks[0].Instrs
	c := ins[len(ins)-1].Callee
	var ids []string
	for _, vc := range c.ValueCands {
		ids = append(ids, string(vc.ID))
	}
	sort.Strings(ids)
	return ids, c.ValueLimit == ir.ValuePartial
}

func TestFunctionValueReadFromAField(t *testing.T) {
	writes := []ir.Instr{
		{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 1}, Field: "keep"},
		{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 2}, Field: "drop"},
	}
	read := []ir.Instr{{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{3}, Args: []ir.LocalID{0}, Field: "drop"}}
	prog := fieldProgram(writes, read)
	Resolve(ir.MemSource(prog))
	if got, partial := calleesOf(prog); len(got) != 1 || got[0] != "B" || partial {
		t.Errorf("want [B] that is all of them, got %v (partial %v)", got, partial)
	}
}

// An object that goes to a call may be written there: the field of it is not traced. Nothing else gives the call a function, so it
// has no candidate, as before this walk.
func TestFunctionValueFieldOfAnObjectThatEscapes(t *testing.T) {
	writes := []ir.Instr{{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 2}, Field: "drop"}}
	read := []ir.Instr{{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{3}, Args: []ir.LocalID{0}, Field: "drop"}}
	call := ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{5}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "A", Symbol: "A"}}
	prog := fieldProgram(writes, read, call)
	Resolve(ir.MemSource(prog))
	if got, partial := calleesOf(prog); len(got) != 0 || partial {
		// nothing was traced to a function: the call has no candidate, as it had before
		t.Errorf("want no candidate, got %v (partial %v)", got, partial)
	}
}

func TestFunctionValueReadFromAConstantElement(t *testing.T) {
	writes := []ir.Instr{
		{Op: ir.OpConst, Dsts: []ir.LocalID{5}, Const: &ir.Const{Kind: "int", Value: "0"}},
		{Op: ir.OpIndexStore, Args: []ir.LocalID{0, 5, 1}, Index: 1},
		{Op: ir.OpConst, Dsts: []ir.LocalID{6}, Const: &ir.Const{Kind: "int", Value: "1"}},
		{Op: ir.OpIndexStore, Args: []ir.LocalID{0, 6, 2}, Index: 2},
	}
	read := []ir.Instr{{Op: ir.OpIndexLoad, Dsts: []ir.LocalID{3}, Args: []ir.LocalID{0, 6}, Index: 2}}
	prog := fieldProgram(writes, read)
	Resolve(ir.MemSource(prog))
	if got, partial := calleesOf(prog); len(got) != 1 || got[0] != "B" || partial {
		t.Errorf("want [B] that is all of them, got %v (partial %v)", got, partial)
	}
}

// The item of a `for` loop over an array is any element of it.
func TestFunctionValueReadFromALoopOverAnArray(t *testing.T) {
	writes := []ir.Instr{
		{Op: ir.OpConst, Dsts: []ir.LocalID{5}, Const: &ir.Const{Kind: "int", Value: "0"}},
		{Op: ir.OpIndexStore, Args: []ir.LocalID{0, 5, 1}, Index: 1},
		{Op: ir.OpIndexStore, Args: []ir.LocalID{0, 5, 2}, Index: 2},
	}
	// local 7: the iterator variable, 8: what into_iter made, 9: the result of next
	pre := []ir.Instr{
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{7}, Type: "T"},
		{Op: ir.OpCall, Dsts: []ir.LocalID{8}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "into_iter", Symbol: intoIterSymbol}},
		{Op: ir.OpStore, Args: []ir.LocalID{7, 8}},
		{Op: ir.OpCall, Dsts: []ir.LocalID{9}, Args: []ir.LocalID{7}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "next", Symbol: nextSymbol}},
		{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{3}, Args: []ir.LocalID{9}, Field: someField},
	}
	prog := fieldProgram(writes, nil, pre...)
	prog.Funcs[0].Locals = append(prog.Funcs[0].Locals, ir.Local{Class: ir.ClassStruct}, ir.Local{Class: ir.ClassStruct}, ir.Local{Class: ir.ClassStruct}, ir.Local{Class: ir.ClassStruct})
	Resolve(ir.MemSource(prog))
	if got, partial := calleesOf(prog); len(got) != 2 || got[0] != "A" || got[1] != "B" || partial {
		t.Errorf("want [A B] that is all of them, got %v (partial %v)", got, partial)
	}
}
