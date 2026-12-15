package ir

import (
	"go/constant"
	"testing"
)

// `match name { "alpha" => .. }` of a Rust function is str::eq(param, "alpha") and a branch on it: the branch is kept, with the
// parameter in its condition, and is decided once the parameter has a constant.
func TestParamBranchesDecideWithTheConstantGiven(t *testing.T) {
	eq := Instr{Op: OpCall, Dsts: []LocalID{2}, Args: []LocalID{0, 1}, Callee: &Callee{Kind: CalleeStatic, Symbol: "std::cmp::PartialEq::eq"}}
	f := constBranchFunc("rust_flow::get", Instr{Op: OpParam, Index: 1, Dsts: []LocalID{0}}, strC(1, "alpha"), eq)
	if g := PruneConstBranches(f); g != f {
		t.Fatal("a branch on a parameter was cut")
	}
	pbs := ParamBranches(f)
	if len(pbs) != 1 || pbs[0].Block != 0 {
		t.Fatalf("ParamBranches = %+v", pbs)
	}
	if got := pbs[0].Cond.Params(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("Params = %v", got)
	}
	if _, ok := pbs[0].Cond.Eval(nil); ok {
		t.Fatal("decided without a constant")
	}
	if taken, ok := pbs[0].Cond.Eval(map[int]constant.Value{1: constant.MakeString("alpha")}); !ok || !taken {
		t.Fatalf("alpha = alpha: %v %v", taken, ok)
	}
	if taken, ok := pbs[0].Cond.Eval(map[int]constant.Value{1: constant.MakeString("beta")}); !ok || taken {
		t.Fatalf("beta = alpha: %v %v", taken, ok)
	}
	if _, ok := pbs[0].Cond.Eval(map[int]constant.Value{1: constant.MakeInt64(3)}); ok {
		t.Fatal("a string against an int was decided")
	}
}

// Go and Dart functions keep no tree: their branches on a parameter are not given constants.
func TestParamBranchesAreRustOnly(t *testing.T) {
	f := constBranchFunc("p.F", Instr{Op: OpParam, Index: 0, Dsts: []LocalID{0}}, intC(1, "1"), Instr{Op: OpBinop, Operator: "==", Dsts: []LocalID{2}, Args: []LocalID{0, 1}})
	if got := ParamBranches(f); got != nil {
		t.Fatalf("ParamBranches = %+v", got)
	}
}
