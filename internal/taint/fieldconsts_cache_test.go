package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A condition under the arguments of a call is answered once and the same each time it is asked: the answer is kept, and keeping
// it does not change it.
func TestCondVerdictUnderArgumentsIsStable(t *testing.T) {
	s := &dartShape{}
	p, k, cond := s.local(ir.ClassString), s.local(ir.ClassString), s.local(ir.ClassBool)
	s.blocks = []ir.Block{{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{p}, Index: 0},
		{Op: ir.OpConst, Dsts: []ir.LocalID{k}, Const: &ir.Const{Kind: "string", Value: "a"}},
		{Op: ir.OpBinop, Dsts: []ir.LocalID{cond}, Args: []ir.LocalID{p, k}, Operator: "=="},
	}, Term: ir.Term{Kind: ir.TermReturn}}}
	f := s.fn("package:p/a.dart#f")
	f.Params = []ir.Param{{Name: "p", Class: ir.ClassString}}
	fns := buildFuncs(t, f)
	fn := fns["package:p/a.dart#f"]
	var c *sg.Value
	for _, in := range fn.Blocks[0].Instrs {
		if in.Op == ir.OpBinop {
			c = in.Dsts[0]
		}
	}
	if c == nil {
		t.Fatal("no condition")
	}
	fc := &fieldConsts{on: true, params: map[constParamKey]memo{}, fields: map[fieldKey]memo{}, external: map[*sg.Func]bool{fn: true}}
	env := &callEnv{fn: fn, argv: []*sg.Value{c}}
	first := fc.condVerdict(c, env)
	for i := 0; i < 3; i++ {
		if got := fc.condVerdict(c, env); got != first {
			t.Fatalf("ask %d: %v, first answer %v", i, got, first)
		}
	}
	if first != verdictUnknown {
		t.Errorf("verdict %v, want unknown (the parameter of a function that outside code calls)", first)
	}
	// a call with more arguments than the cache tells apart is answered the same
	long := &callEnv{fn: fn, argv: make([]*sg.Value, maxEnvArgs+2)}
	long.argv[0] = c
	if got := fc.condVerdict(c, long); got != first {
		t.Errorf("long call: %v, want %v", got, first)
	}
	// another call of the same function asks again, and gets the answer for its own arguments
	if got := fc.condVerdict(c, &callEnv{fn: fn, argv: []*sg.Value{nil}}); got != first {
		t.Errorf("other arguments: %v, want %v", got, first)
	}
}
