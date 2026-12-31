package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// comparedField is the field_load that the branch at the end of b compares by `==` with a value that with accepts, and that
// value: the field is on either side.
func comparedField(b *sg.Block, with func(*sg.Value) bool) (load *sg.Instr, other *sg.Value, ok bool) {
	t := b.Terminator()
	if t == nil || t.Op != sg.OpBranch || len(t.Args) != 1 || t.Args[0] == nil || t.Args[0].Instr == nil {
		return nil, nil, false
	}
	c := t.Args[0].Instr
	if c.Op != ir.OpBinop || c.IR == nil || c.IR.Operator != "==" || len(c.Args) != 2 || c.Args[0] == nil || c.Args[1] == nil {
		return nil, nil, false
	}
	for side := range 2 {
		other = throughCopies(c.Args[side])
		f := throughCopies(c.Args[1-side])
		if with(other) && f.Instr != nil && f.Instr.Op == ir.OpFieldLoad && f.Instr.IR != nil && len(f.Instr.Args) == 1 {
			return f.Instr, other, true
		}
	}
	return nil, nil, false
}

// trueArm is the block that is entered only when the condition of the branch at the end of b is true, or nil: a block that
// other ways lead to too (`case 1, 2:`) says nothing of the condition.
func trueArm(b *sg.Block) *sg.Block {
	for i, e := range b.Edges {
		if e.Kind == ir.EdgeTrue && i < len(b.Succs) && len(b.Succs[i].Preds) == 1 {
			return b.Succs[i]
		}
	}
	return nil
}
