package sg

import "testing"

// A side that is left out is worth an analysis of its own only when it does something, or when a join reads from it.
func TestLeavesOut(t *testing.T) {
	jump := &Instr{Op: OpJump}
	load := &Instr{Op: "load"}
	phi := &Instr{Op: OpPhi}
	// block 0 branches to block 1, which goes on to block 2, and to block 2 itself
	fn := func(side, join []*Instr) *Func {
		b := []*Block{{Index: 0}, {Index: 1, Instrs: side}, {Index: 2, Instrs: join}}
		b[0].Succs = []*Block{b[1], b[2]}
		b[1].Succs = []*Block{b[2]}
		return &Func{Blocks: b}
	}
	for _, c := range []struct {
		name string
		fn   *Func
		live []bool
		want bool
	}{
		{"nothing left out", fn([]*Instr{load, jump}, nil), []bool{true, true, true}, false},
		{"a side that only jumps", fn([]*Instr{jump}, []*Instr{load}), []bool{true, false, true}, false},
		{"a side that does something", fn([]*Instr{load, jump}, nil), []bool{true, false, true}, true},
		{"a join that reads from the side", fn([]*Instr{jump}, []*Instr{phi, load}), []bool{true, false, true}, true},
	} {
		if got := c.fn.LeavesOut(c.live); got != c.want {
			t.Errorf("%s: LeavesOut = %v, want %v", c.name, got, c.want)
		}
	}
}
