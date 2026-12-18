package irssa

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The Go extractor never gives these shapes (an allocation whose local is written again, an allocation that a return or a
// branch reads, a load into a local that is written more than once; the blocks of a recover root hold nothing that a
// promoted variable reads), so the comparison with go/ssa in check_test.go cannot tell a promotion that is not held back, or
// roots that are not given to ssabuild. These tests do, on IR built by hand (the IR of another language can have them;
// TestLoadIntoAMultiplyWrittenLocalKeepsItsWrites in malformed_test.go is the one for the load).

// An allocation whose local another instruction writes as well is not a candidate: its address would no longer be the
// one that the alloc made.
func TestAllocWrittenTwiceIsNotPromoted(t *testing.T) {
	f := handFunc(2, []ir.Param{{Name: "p"}}, []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{1}, Index: 0},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{0}, Type: "T"},
		{Op: ir.OpStore, Args: []ir.LocalID{0, 1}},
		{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstNil}},
	})
	fm, err := Build(f)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Promoted[0] {
		t.Errorf("the allocation is written twice and was promoted: %v", fm.Promoted)
	}
	if !fm.Variables[0] {
		t.Errorf("the local that two instructions write is a variable: %v", fm.Variables)
	}
}

// An allocation that a return reads (not through a load) is read as an address: it stays in memory.
func TestAllocReadByAReturnIsNotPromoted(t *testing.T) {
	f := handFunc(2, []ir.Param{{Name: "p"}}, []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{1}, Index: 0},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{0}, Type: "T"},
		{Op: ir.OpStore, Args: []ir.LocalID{0, 1}},
	}, 0)
	fm, err := Build(f)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Promoted[0] {
		t.Errorf("the allocation is returned and was promoted: %v", fm.Promoted)
	}
}

// The same for the condition of a branch.
func TestAllocReadByABranchIsNotPromoted(t *testing.T) {
	f := handFunc(2, []ir.Param{{Name: "p"}}, []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{1}, Index: 0},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{0}, Type: "T"},
		{Op: ir.OpStore, Args: []ir.LocalID{0, 1}},
	})
	f.Blocks[0].Term = ir.Term{Kind: ir.TermBranch, Cond: 0}
	f.Blocks[0].Succs = []ir.Edge{{To: 1, Kind: ir.EdgeTrue}, {To: 2, Kind: ir.EdgeFalse}}
	f.Blocks = append(f.Blocks,
		ir.Block{ID: 1, Term: ir.Term{Kind: ir.TermReturn}},
		ir.Block{ID: 2, Term: ir.Term{Kind: ir.TermReturn}})
	fm, err := Build(f)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Promoted[0] {
		t.Errorf("the allocation is the condition of a branch and was promoted: %v", fm.Promoted)
	}
}

// The block of a recover root is not reached from the entry, but a definition and its use in it are still resolved:
// ssabuild is given the roots.
func TestUseInTheBlockOfARecoverRootIsResolved(t *testing.T) {
	f := &ir.Func{ID: "f", Roots: []ir.BlockID{0, 1}}
	for i := 0; i < 2; i++ {
		f.Locals = append(f.Locals, ir.Local{Name: string(rune('a' + i))})
	}
	f.Blocks = []ir.Block{
		{ID: 0, Term: ir.Term{Kind: ir.TermReturn}},
		{ID: 1, Instrs: []ir.Instr{
			{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstNil}},
			{Op: ir.OpConst, Dsts: []ir.LocalID{0}, Const: &ir.Const{Kind: ir.ConstNil}},
			{Op: ir.OpCopy, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}},
		}, Term: ir.Term{Kind: ir.TermReturn}},
	}
	fm, err := Build(f)
	if err != nil {
		t.Fatal(err)
	}
	got := fm.Operand(1, 2, 0)
	want := Ref{Kind: RefInstr, Block: 1, Index: 1}
	if got != want {
		t.Errorf("the use in the block of the recover root resolves to %v, want %v", got, want)
	}
}
