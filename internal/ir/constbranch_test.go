package ir

import "testing"

func constBranchFunc(id FuncID, cond ...Instr) *Func {
	last := LocalID(len(cond) - 1)
	return &Func{
		ID:     id,
		Locals: make([]Local, len(cond)+1),
		Blocks: []Block{
			{ID: 0, Instrs: cond, Term: Term{Kind: TermBranch, Cond: last}, Succs: []Edge{{1, EdgeTrue}, {2, EdgeFalse}}},
			{ID: 1, Instrs: []Instr{{Op: OpConst, Dsts: []LocalID{LocalID(len(cond))}, Const: &Const{Kind: ConstInt, Value: "1"}}}, Term: Term{Kind: TermJump}, Succs: []Edge{{3, EdgeNormal}}},
			{ID: 2, Term: Term{Kind: TermJump}, Succs: []Edge{{3, EdgeNormal}}},
			{ID: 3, Term: Term{Kind: TermReturn}},
		},
	}
}

func boolC(l LocalID, v string) Instr {
	return Instr{Op: OpConst, Dsts: []LocalID{l}, Const: &Const{Kind: ConstBool, Value: v}}
}

func intC(l LocalID, v string) Instr {
	return Instr{Op: OpConst, Dsts: []LocalID{l}, Const: &Const{Kind: ConstInt, Value: v}}
}

func TestPruneConstBranchesCutsTheSideThatDoesNotRun(t *testing.T) {
	f := constBranchFunc("p.F", boolC(0, "false"))
	g := PruneConstBranches(f)
	if g == f || f.Blocks[0].Term.Kind != TermBranch {
		t.Fatal("the function was changed in place or not cut")
	}
	if b := g.Blocks[0]; b.Term.Kind != TermJump || len(b.Succs) != 1 || b.Succs[0] != (Edge{2, EdgeNormal}) {
		t.Fatalf("block 0 = %+v", b)
	}
	if len(g.Blocks[1].Instrs) != 0 || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("the dead arm is kept: %+v", g.Blocks[1])
	}
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestPruneConstBranchesEvaluatesComparisons(t *testing.T) {
	f := constBranchFunc("p.F", intC(0, "2"), intC(1, "1"), Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}}, Instr{Op: OpUnop, Operator: "!", Dsts: []LocalID{3}, Args: []LocalID{2}})
	g := PruneConstBranches(f)
	if g.Blocks[0].Succs[0].To != 1 {
		t.Fatalf("!(2 == 1) must run the true side: %+v", g.Blocks[0])
	}
	if g.Blocks[2].Term.Kind != TermUnreachable {
		t.Fatal("the false side is kept")
	}
}

func TestPruneConstBranchesKeepsWhatIsNotConstant(t *testing.T) {
	cases := map[string]*Func{
		"param": constBranchFunc("p.F", Instr{Op: OpParam, Dsts: []LocalID{0}}),
		"twice": constBranchFunc("p.F", boolC(0, "false"), boolC(0, "true")),
		"mixed": constBranchFunc("p.F", intC(0, "1"), boolC(1, "true"), Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}}),
		"order": constBranchFunc("p.F", boolC(0, "true"), boolC(1, "false"), Instr{Op: OpBinop, Operator: "<", Dsts: []LocalID{2}, Args: []LocalID{0, 1}}),
		"truncated": constBranchFunc("p.F",
			Instr{Op: OpConst, Dsts: []LocalID{0}, Const: &Const{Kind: ConstString, Value: "same", Truncated: true}},
			Instr{Op: OpConst, Dsts: []LocalID{1}, Const: &Const{Kind: ConstString, Value: "same", Truncated: true}},
			Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}}),
		"rust call that is not an equality": constBranchFunc("p::F", strC(0, "a"), strC(1, "b"), Instr{Op: OpCall, Dsts: []LocalID{2}, Args: []LocalID{0, 1}, Callee: &Callee{Kind: CalleeStatic, Symbol: "std::cmp::PartialOrd::lt"}}),
		"nocond":                            constBranchFunc("p.F", Instr{Op: OpCall, Dsts: []LocalID{0}}),
	}
	for name, f := range cases {
		if g := PruneConstBranches(f); g != f {
			t.Errorf("%s: the branch was cut", name)
		}
	}
}

func TestPruneConstBranchesCutsDart(t *testing.T) {
	f := constBranchFunc("package:a/a.dart.F", intC(0, "1"), intC(1, "2"), Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}})
	g := PruneConstBranches(f)
	if g == f || g.Blocks[0].Succs[0] != (Edge{2, EdgeNormal}) || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("the dart branch was not cut: %+v", g.Blocks)
	}
}

// A Dart bool never equals an int: `1 == true` is decided false (constcmp.Fold), so the true side is cut. The same comparison in Go
// stays undecided (the "mixed" case above).
func TestPruneConstBranchesCutsDartBoolAgainstInt(t *testing.T) {
	f := constBranchFunc("package:a/a.dart.F", intC(0, "1"), boolC(1, "true"), Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}})
	g := PruneConstBranches(f)
	if g == f || g.Blocks[0].Succs[0] != (Edge{2, EdgeNormal}) || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("the dart bool == int branch was not cut: %+v", g.Blocks)
	}
}

// A Dart local that a closure captures and assigns lives in a cell: the condition is a load of the cell, not a constant, so
// the branch stays even when the cell was first set to a constant.
func TestPruneConstBranchesKeepsDartCapturedVariable(t *testing.T) {
	f := constBranchFunc("package:a/a.dart.F",
		Instr{Op: OpAlloc, Dsts: []LocalID{0}},
		boolC(1, "false"),
		Instr{Op: OpStore, Args: []LocalID{0, 1}},
		Instr{Op: OpMakeClosure, Dsts: []LocalID{2}, Args: []LocalID{0}},
		Instr{Op: OpLoad, Dsts: []LocalID{3}, Args: []LocalID{0}},
	)
	g := PruneConstBranches(f)
	if g != f || g.Blocks[0].Term.Kind != TermBranch || g.Blocks[1].Term.Kind == TermUnreachable || g.Blocks[2].Term.Kind == TermUnreachable {
		t.Fatalf("a branch on a captured variable was cut: %+v", g.Blocks)
	}
}

func strC(l LocalID, v string) Instr {
	return Instr{Op: OpConst, Dsts: []LocalID{l}, Const: &Const{Kind: ConstString, Value: v}}
}

func rustStrEq(dst LocalID, a, b LocalID) Instr {
	return Instr{Op: OpCall, Dsts: []LocalID{dst}, Args: []LocalID{a, b}, Callee: &Callee{Kind: CalleeStatic, Symbol: "std::cmp::PartialEq::eq"}}
}

// `match "beta" { "alpha" => .., _ => .. }` is str::eq("beta", "alpha") compared with 0: the arm of "alpha" is cut, and a
// scrutinee that is not a constant keeps both.
func TestPruneConstBranchesCutsRustStringMatch(t *testing.T) {
	cmp := func(scrut Instr) *Func {
		return constBranchFunc("p::F", scrut, Instr{Op: OpCopy, Dsts: []LocalID{1}, Args: []LocalID{0}}, strC(2, "alpha"), rustStrEq(3, 1, 2), intC(4, "0"),
			Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{5}, Args: []LocalID{3, 4}})
	}
	g := PruneConstBranches(cmp(strC(0, "beta")))
	// eq is false, so `eq == 0` is true: the true side runs
	if g.Blocks[0].Succs[0] != (Edge{1, EdgeNormal}) || g.Blocks[2].Term.Kind != TermUnreachable {
		t.Fatalf("the string match was not cut: %+v", g.Blocks)
	}
	g = PruneConstBranches(cmp(strC(0, "alpha")))
	if g.Blocks[0].Succs[0] != (Edge{2, EdgeNormal}) || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("the equal string was cut the wrong way: %+v", g.Blocks)
	}
	f := cmp(Instr{Op: OpParam, Dsts: []LocalID{0}})
	if PruneConstBranches(f) != f {
		t.Fatal("a match on a parameter was cut")
	}
	// a cut string is not the whole value
	cut := cmp(Instr{Op: OpConst, Dsts: []LocalID{0}, Const: &Const{Kind: ConstString, Value: "be", Truncated: true}})
	if PruneConstBranches(cut) != cut {
		t.Fatal("a truncated string was compared")
	}
}

// `if false { .. }` and `if true { .. }` in Rust: only the side that does not run is emptied, and the function stays valid.
func TestPruneConstBranchesCutsRustBoolConstant(t *testing.T) {
	g := PruneConstBranches(constBranchFunc("p::F", boolC(0, "false")))
	if b := g.Blocks[0]; b.Term.Kind != TermJump || len(b.Succs) != 1 || b.Succs[0] != (Edge{2, EdgeNormal}) {
		t.Fatalf("if false: block 0 = %+v", b)
	}
	if len(g.Blocks[1].Instrs) != 0 || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Fatalf("if false: the true side is kept: %+v", g.Blocks[1])
	}
	if g.Blocks[2].Term.Kind == TermUnreachable {
		t.Fatalf("if false: the side that runs was cut: %+v", g.Blocks[2])
	}
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}

	g = PruneConstBranches(constBranchFunc("p::F", boolC(0, "true")))
	if b := g.Blocks[0]; b.Term.Kind != TermJump || len(b.Succs) != 1 || b.Succs[0] != (Edge{1, EdgeNormal}) {
		t.Fatalf("if true: block 0 = %+v", b)
	}
	if len(g.Blocks[1].Instrs) == 0 || g.Blocks[1].Term.Kind == TermUnreachable {
		t.Fatalf("if true: the side that runs was cut: %+v", g.Blocks[1])
	}
	if g.Blocks[2].Term.Kind != TermUnreachable {
		t.Fatalf("if true: the false side is kept: %+v", g.Blocks[2])
	}
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestPruneConstBranchesReadsDartCopyOfConstant(t *testing.T) {
	copyOf := func(dst, src LocalID) Instr { return Instr{Op: OpCopy, Dsts: []LocalID{dst}, Args: []LocalID{src}} }
	eq := func(dst, a, b LocalID) Instr {
		return Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{dst}, Args: []LocalID{a, b}}
	}
	once := constBranchFunc("package:a/a.dart.F", intC(0, "0"), copyOf(1, 0), intC(2, "1"), eq(3, 1, 2))
	if g := PruneConstBranches(once); g == once || g.Blocks[1].Term.Kind != TermUnreachable {
		t.Errorf("the branch on a copy of a constant was not cut: %+v", g.Blocks)
	}
	// var k = 0; ... k = 1;
	twice := constBranchFunc("package:a/a.dart.F", intC(0, "0"), intC(1, "1"), copyOf(2, 0), copyOf(2, 1), eq(4, 2, 0))
	if g := PruneConstBranches(twice); g != twice {
		t.Errorf("the branch on a local written twice was cut: %+v", g.Blocks)
	}
}
