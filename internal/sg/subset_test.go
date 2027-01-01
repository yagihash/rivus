package sg_test

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

func TestSubsetHoldsWhatIsReached(t *testing.T) {
	call := func(callee string) []ir.Block {
		return []ir.Block{{Instrs: []ir.Instr{{Op: ir.OpCall, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: ir.FuncID(callee), Symbol: callee}}}, Term: ir.Term{Kind: ir.TermReturn}}}
	}
	ret := []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}
	p, err := sg.Build(ir.MemSource(&ir.Program{Funcs: []*ir.Func{
		{ID: "a", Blocks: call("b")}, {ID: "b", Blocks: ret}, {ID: "c", Blocks: call("d")}, {ID: "d", Blocks: ret},
	}}))
	if err != nil {
		t.Fatal(err)
	}
	reach := p.Reach(p.ByID["a"], nil)
	part := p.Subset(reach)
	var ids []string
	for _, f := range part.Funcs {
		ids = append(ids, f.ID)
	}
	if !slices.Equal(ids, []string{"a", "b"}) || len(part.ByID) != 2 || part.ByID["b"] != p.ByID["b"] {
		t.Errorf("subset %q, %d by ID", ids, len(part.ByID))
	}
}
