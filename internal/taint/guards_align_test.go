package taint

import (
	"go/constant"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A bool against the int 1 is true only for Rust (switchInt on a bool); in Dart `flag == 1` is always false, and
// `flag != 1` always true.
func TestEvalValueBoolAgainstIntByLanguage(t *testing.T) {
	cases := []struct {
		name string
		fn   ir.FuncID
		want bool
		ok   bool
	}{
		{"rust aligns", "crate::f", true, true},
		{"dart is false", "package:a/a.dart::f", false, true},
		{"go stays undecided", "main.f", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			flag := &sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstBool, Value: "true"}}
			one := &sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstInt, Value: "1"}}
			cmp := &sg.Value{Kind: sg.KResult}
			blk := &sg.Block{Func: &sg.Func{ID: string(c.fn)}}
			cmp.Instr = &sg.Instr{Op: ir.OpBinop, Block: blk, Args: []*sg.Value{flag, one}, IR: &sg.InstrInfo{Operator: "=="}}
			v, ok := evalValue(cmp, nil, 0)
			if ok != c.ok || (ok && constant.BoolVal(v) != c.want) {
				t.Fatalf("got (%v, %v), want (%v, %v)", v, ok, c.want, c.ok)
			}
		})
	}
}

func TestEvalValueDartBoolNotEqualInt(t *testing.T) {
	flag := &sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstBool, Value: "false"}}
	zero := &sg.Value{Kind: sg.KConst, Const: &ir.Const{Kind: ir.ConstInt, Value: "0"}}
	blk := &sg.Block{Func: &sg.Func{ID: "package:a/a.dart::f"}}
	for _, c := range []struct {
		op   string
		want bool
	}{{"==", false}, {"!=", true}} {
		cmp := &sg.Value{Kind: sg.KResult}
		cmp.Instr = &sg.Instr{Op: ir.OpBinop, Block: blk, Args: []*sg.Value{flag, zero}, IR: &sg.InstrInfo{Operator: c.op}}
		if v, ok := evalValue(cmp, nil, 0); !ok || constant.BoolVal(v) != c.want {
			t.Fatalf("false %s 0: got (%v, %v), want %v", c.op, v, ok, c.want)
		}
	}
}
