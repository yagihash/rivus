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

// The answer under the arguments of a call is kept for those arguments and no others: a condition on a field of an object that
// each call makes right there is true for one call and false for the other, though neither answer is known without the
// arguments. The calls are asked in both orders, so an answer that is kept for the first one does not pass for the second.
func TestCondVerdictUnderArgumentsTellsCallsApart(t *testing.T) {
	const ctorID, checkID, callerID = "package:p/a.dart#K.new", "package:p/a.dart#check", "package:p/a.dart#caller"
	ctorShape := &dartShape{}
	m, o := ctorShape.local(ir.ClassString), ctorShape.local(ir.ClassContainer)
	ctorShape.locals[o].Type = "K"
	ctorShape.blocks = []ir.Block{{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{m}, Index: 0},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{o}, Type: "K", Class: ir.ClassContainer},
		{Op: ir.OpFieldStore, Args: []ir.LocalID{o, m}, Field: "mode"},
	}, Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{o}}}}
	ctor := ctorShape.fn(ctorID)
	ctor.Params = []ir.Param{{Name: "m", Class: ir.ClassString}}

	checkShape := &dartShape{}
	k, mode, a, cond := checkShape.local(ir.ClassContainer), checkShape.local(ir.ClassString), checkShape.local(ir.ClassString), checkShape.local(ir.ClassBool)
	checkShape.locals[k].Type = "K"
	checkShape.blocks = []ir.Block{{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{k}, Index: 0},
		{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{mode}, Args: []ir.LocalID{k}, Field: "mode"},
		{Op: ir.OpConst, Dsts: []ir.LocalID{a}, Const: &ir.Const{Kind: "string", Value: "a"}},
		{Op: ir.OpBinop, Dsts: []ir.LocalID{cond}, Args: []ir.LocalID{mode, a}, Operator: "=="},
	}, Term: ir.Term{Kind: ir.TermReturn}}}
	check := checkShape.fn(checkID)
	check.Params = []ir.Param{{Name: "k", Type: "K", Class: ir.ClassContainer}}

	callerShape := &dartShape{}
	ca, cb := callerShape.local(ir.ClassString), callerShape.local(ir.ClassString)
	ka, kb := callerShape.local(ir.ClassContainer), callerShape.local(ir.ClassContainer)
	callerShape.locals[ka].Type, callerShape.locals[kb].Type = "K", "K"
	newK := func(dst, arg ir.LocalID) ir.Instr {
		return ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{dst}, Args: []ir.LocalID{arg}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: ctorID, Symbol: ctorID}}
	}
	callerShape.blocks = []ir.Block{{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpConst, Dsts: []ir.LocalID{ca}, Const: &ir.Const{Kind: "string", Value: "a"}},
		{Op: ir.OpConst, Dsts: []ir.LocalID{cb}, Const: &ir.Const{Kind: "string", Value: "b"}},
		newK(ka, ca), newK(kb, cb),
	}, Term: ir.Term{Kind: ir.TermReturn}}}
	caller := callerShape.fn(callerID)

	fns := buildFuncs(t, ctor, check, caller)
	var c *sg.Value
	for _, in := range fns[checkID].Blocks[0].Instrs {
		if in.Op == ir.OpBinop {
			c = in.Dsts[0]
		}
	}
	var made []*sg.Value
	for _, in := range fns[callerID].Blocks[0].Instrs {
		if in.Op == ir.OpCall {
			made = append(made, in.Dsts[0])
		}
	}
	if c == nil || len(made) != 2 {
		t.Fatalf("condition %v, objects made %d", c, len(made))
	}
	prog := &sg.Program{Funcs: []*sg.Func{fns[ctorID], fns[checkID], fns[callerID]}, ByID: fns, IR: &ir.Program{Types: []ir.TypeInfo{{ID: "K"}}}}
	fc := newFieldConsts(prog)
	if got := fc.condVerdict(c, nil); got != verdictUnknown {
		t.Fatalf("without the arguments: %v, want unknown (the field is \"a\" or \"b\")", got)
	}
	for i, want := range []struct {
		obj int
		v   verdict
	}{{0, verdictTrue}, {1, verdictFalse}, {0, verdictTrue}, {1, verdictFalse}} {
		env := &callEnv{fn: fns[checkID], argv: []*sg.Value{made[want.obj]}}
		if got := fc.condVerdict(c, env); got != want.v {
			t.Errorf("ask %d (object %d): %v, want %v", i, want.obj, got, want.v)
		}
	}
}
