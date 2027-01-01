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
	if taken, ok := pbs[0].Cond.Eval(map[int]ArgFact{1: {Const: constant.MakeString("alpha")}}); !ok || !taken {
		t.Fatalf("alpha = alpha: %v %v", taken, ok)
	}
	if taken, ok := pbs[0].Cond.Eval(map[int]ArgFact{1: {Const: constant.MakeString("beta")}}); !ok || taken {
		t.Fatalf("beta = alpha: %v %v", taken, ok)
	}
	if _, ok := pbs[0].Cond.Eval(map[int]ArgFact{1: {Const: constant.MakeInt64(3)}}); ok {
		t.Fatal("a string against an int was decided")
	}
}

// A Go or Dart function keeps the branches that select by name only: a parameter against a string by `==` or `!=`, negated or
// not. A flag, a number or an order between strings is not one (Rust, which picks an arm by any of them, keeps them all).
func TestParamBranchesSelectByName(t *testing.T) {
	param := Instr{Op: OpParam, Index: 0, Dsts: []LocalID{0}}
	cmp := func(op string, a, b LocalID) Instr {
		return Instr{Op: OpBinop, Operator: op, Dsts: []LocalID{2}, Args: []LocalID{a, b}}
	}
	for _, lang := range []string{"p.F", "package:p/a.dart#F"} {
		for _, c := range []struct {
			name string
			in   []Instr
			want int
		}{
			{"name ==", []Instr{param, strC(1, "o"), cmp("==", 0, 1)}, 1},
			{"== name, reversed", []Instr{param, strC(1, "o"), cmp("==", 1, 0)}, 1},
			{"name !=", []Instr{param, strC(1, "o"), cmp("!=", 0, 1)}, 1},
			{"order of strings", []Instr{param, strC(1, "o"), cmp("<", 0, 1)}, 0},
			{"number", []Instr{param, intC(1, "1"), cmp("==", 0, 1)}, 0},
		} {
			if got := ParamBranches(constBranchFunc(FuncID(lang), c.in...)); len(got) != c.want {
				t.Errorf("%s, %s: ParamBranches = %+v, want %d", lang, c.name, got, c.want)
			}
		}
	}
}
