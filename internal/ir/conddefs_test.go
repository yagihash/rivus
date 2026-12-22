package ir

import "testing"

// A variable that is a cell (`k := 1` of Go) decides a branch only where it can hold one value wherever it is read.
func TestPruneConstBranchesReadsACellOfOneValue(t *testing.T) {
	alloc := Instr{Op: OpAlloc, Dsts: []LocalID{0}}
	store := Instr{Op: OpStore, Args: []LocalID{0, 1}}
	// the condition is the load at the end: its local is the number of the instructions before it
	fn := func(before ...Instr) *Func {
		return constBranchFunc("p.F", append(before, Instr{Op: OpLoad, Dsts: []LocalID{LocalID(len(before))}, Args: []LocalID{0}})...)
	}
	no := boolC(1, "false")
	g := PruneConstBranches(fn(alloc, no, store))
	if g.Blocks[0].Term.Kind != TermJump || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("a variable that is written once was not read: %+v", g.Blocks)
	}
	keep := map[string]*Func{
		"written twice":            fn(alloc, no, store, store),
		"read before the store":    fn(alloc, no, Instr{Op: OpLoad, Dsts: []LocalID{9}, Args: []LocalID{0}}, store),
		"address given to a call":  fn(alloc, no, store, Instr{Op: OpCall, Args: []LocalID{0}}),
		"address stored":           fn(alloc, no, store, Instr{Op: OpStore, Args: []LocalID{9, 0}}),
		"captured by a closure":    fn(alloc, no, store, Instr{Op: OpMakeClosure, Dsts: []LocalID{9}, Args: []LocalID{0}}),
		"stored value not a const": fn(alloc, Instr{Op: OpParam, Dsts: []LocalID{1}}, store),
		"no store":                 fn(alloc, no),
	}
	for name, f := range keep {
		f.Locals = make([]Local, 10)
		if g := PruneConstBranches(f); g != f {
			t.Errorf("%s: the branch was cut", name)
		}
	}
}
