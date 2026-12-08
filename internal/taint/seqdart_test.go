package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// dartShape is a function of Dart made by hand: the shapes that seqdart.go decides, without the extractor of Dart.
type dartShape struct {
	locals []ir.Local
	blocks []ir.Block
}

func (s *dartShape) local(class ir.TypeClass) ir.LocalID {
	s.locals = append(s.locals, ir.Local{Class: class})
	return ir.LocalID(len(s.locals) - 1)
}

func (s *dartShape) fn(id string) *ir.Func {
	return &ir.Func{ID: ir.FuncID(id), Symbol: id, Locals: s.locals, Blocks: s.blocks, Roots: []ir.BlockID{0}, Entry: true}
}

func startCall(dst, c ir.LocalID) ir.Instr {
	return ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{dst}, Args: []ir.LocalID{c}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: symRangeStart}}
}

func nextCall(ok, k, v, it ir.LocalID) ir.Instr {
	return ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{ok, k, v}, Args: []ir.LocalID{it}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: symRangeNext}}
}

// generator is a generator whose body is the stores: "one" (a store of the parameter), "star" (a store of what the loop over the
// parameter reads: a `yield*`) or "loop" (a store of the parameter in a block that goes back to itself).
func generator(id string, stores ...string) *ir.Func {
	s := &dartShape{}
	v := s.local(ir.ClassString)
	g := s.local(ir.ClassContainer)
	c := s.local(ir.ClassNumber)
	cond := s.local(ir.ClassBool)
	cur := ir.Block{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpParam, Dsts: []ir.LocalID{v}, Index: 0},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{g}, Type: "generated", Class: ir.ClassContainer},
		{Op: ir.OpConst, Dsts: []ir.LocalID{c}, Const: &ir.Const{Kind: "int", Value: "0"}},
		{Op: ir.OpConst, Dsts: []ir.LocalID{cond}, Const: &ir.Const{Kind: "bool", Value: "true"}},
	}}
	var done []ir.Block
	for _, st := range stores {
		store := ir.Instr{Op: ir.OpIndexStore, Args: []ir.LocalID{g, c, v}}
		if strings.HasPrefix(st, "call:") {
			// a `yield*` of the result of a static call of the named function
			r := s.local(ir.ClassContainer)
			cur.Instrs = append(cur.Instrs, ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{r}, Args: []ir.LocalID{v},
				Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: ir.FuncID(st[len("call:"):]), Symbol: st[len("call:"):]}})
			it, ok, k, e := s.local(ir.ClassContainer), s.local(ir.ClassBool), s.local(ir.ClassNumber), s.local(ir.ClassString)
			cur.Instrs = append(cur.Instrs, startCall(it, r), nextCall(ok, k, e, it))
			store.Args[2] = e
		}
		if st == "star" {
			it, ok, k, e := s.local(ir.ClassContainer), s.local(ir.ClassBool), s.local(ir.ClassNumber), s.local(ir.ClassString)
			cur.Instrs = append(cur.Instrs, startCall(it, v), nextCall(ok, k, e, it))
			store.Args[2] = e
		}
		if st == "loop" {
			// the store is in a block of its own that is its own successor
			body := ir.BlockID(len(done) + 1)
			cur.Term = ir.Term{Kind: ir.TermJump}
			cur.Succs = []ir.Edge{{To: body, Kind: ir.EdgeNormal}}
			done = append(done, cur)
			cur = ir.Block{ID: body, Instrs: []ir.Instr{store}, Term: ir.Term{Kind: ir.TermBranch, Cond: cond},
				Succs: []ir.Edge{{To: body, Kind: ir.EdgeTrue}, {To: body + 1, Kind: ir.EdgeFalse}}}
			done = append(done, cur)
			cur = ir.Block{ID: body + 1}
			continue
		}
		cur.Instrs = append(cur.Instrs, store)
	}
	cur.Term = ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{g}}
	s.blocks = append(done, cur)
	f := s.fn(id)
	f.Params = []ir.Param{{Name: "v", Class: ir.ClassString}}
	return f
}

func buildFuncs(t *testing.T, fs ...*ir.Func) map[string]*sg.Func {
	t.Helper()
	prog := &ir.Program{Funcs: fs}
	if err := prog.Validate(); err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*sg.Func{}
	for _, f := range g.Funcs {
		out[f.ID] = f
	}
	return out
}

// How many values a generator gives is said by its shape: one `yield` that is not in a loop and not a `yield*`.
func TestDartGeneratorYields(t *testing.T) {
	fns := buildFuncs(t,
		generator("package:p/a.dart#one", "one"),
		generator("package:p/a.dart#two", "one", "one"),
		generator("package:p/a.dart#star", "star"),
		generator("package:p/a.dart#loop", "loop"),
		// a `yield*` is the number its generator gives
		generator("package:p/a.dart#starOne", "call:package:p/a.dart#one"),
		generator("package:p/a.dart#starTwo", "call:package:p/a.dart#two"),
		generator("package:p/a.dart#starStarOne", "call:package:p/a.dart#starOne"),
		generator("package:p/a.dart#yieldStar", "one", "call:package:p/a.dart#one"),
		generator("package:p/a.dart#starOfLoop", "call:package:p/a.dart#loop"),
		generator("package:p/a.dart#starNotGen", "call:package:p/a.dart#nothing"),
		generator("package:p/a.dart#selfStar", "call:package:p/a.dart#selfStar"),
		generator("package:p/a.dart#ping", "call:package:p/a.dart#pong"),
		generator("package:p/a.dart#pong", "call:package:p/a.dart#ping"),
		generator("package:p/a.dart#starInLoop", "loop", "call:package:p/a.dart#one"),
		plainFunc("package:p/a.dart#nothing"),
	)
	k := &seqKeeper{}
	for id, want := range map[string]int{"package:p/a.dart#one": 1, "package:p/a.dart#two": 2, "package:p/a.dart#star": -1, "package:p/a.dart#loop": -1,
		"package:p/a.dart#starOne": 1, "package:p/a.dart#starTwo": 2, "package:p/a.dart#starStarOne": 1, "package:p/a.dart#yieldStar": 2,
		"package:p/a.dart#starOfLoop": -1, "package:p/a.dart#starNotGen": -1, "package:p/a.dart#selfStar": -1,
		"package:p/a.dart#ping": -1, "package:p/a.dart#pong": -1, "package:p/a.dart#starInLoop": -1} {
		if got := k.genYields(fns[id]); got != want {
			t.Errorf("%s: %d yields, want %d", id, got, want)
		}
	}
}

// plainFunc is a function that is not a generator.
func plainFunc(id string) *ir.Func {
	s := &dartShape{}
	v := s.local(ir.ClassString)
	s.blocks = []ir.Block{{ID: 0, Instrs: []ir.Instr{{Op: ir.OpParam, Dsts: []ir.LocalID{v}, Index: 0}}, Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{v}}}}
	f := s.fn(id)
	f.Params = []ir.Param{{Name: "v", Class: ir.ClassString}}
	return f
}

// list makes a list with the stores, then does what the extra says with it.
func list(id string, stores int, extra string) *ir.Func {
	s := &dartShape{}
	l := s.local(ir.ClassContainer)
	c := s.local(ir.ClassNumber)
	x := s.local(ir.ClassString)
	b := ir.Block{ID: 0, Instrs: []ir.Instr{
		{Op: ir.OpConst, Dsts: []ir.LocalID{x}, Const: &ir.Const{Kind: "string", Value: "x"}},
		{Op: ir.OpAlloc, Dsts: []ir.LocalID{l}, Type: "dart:core#List", Class: ir.ClassContainer},
		{Op: ir.OpConst, Dsts: []ir.LocalID{c}, Const: &ir.Const{Kind: "int", Value: "0"}},
	}}
	for i := 0; i < stores; i++ {
		b.Instrs = append(b.Instrs, ir.Instr{Op: ir.OpIndexStore, Args: []ir.LocalID{l, c, x}})
	}
	if extra == "pass" {
		b.Instrs = append(b.Instrs, ir.Instr{Op: ir.OpCall, Args: []ir.LocalID{l}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: "package:p/a.dart#grow"}})
	}
	b.Instrs = append(b.Instrs, startCall(s.local(ir.ClassContainer), l))
	b.Term = ir.Term{Kind: ir.TermReturn}
	s.blocks = []ir.Block{b}
	return s.fn(id)
}

// A collection that the function makes has one element for sure when one store writes it and nothing else can.
func TestDartSingleElement(t *testing.T) {
	grow := &ir.Func{ID: "package:p/a.dart#grow", Symbol: "package:p/a.dart#grow", Locals: []ir.Local{{Class: ir.ClassContainer}},
		Blocks: []ir.Block{{ID: 0, Instrs: []ir.Instr{{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0}}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots:  []ir.BlockID{0}, Entry: true, Params: []ir.Param{{Name: "l", Class: ir.ClassContainer}}}
	fns := buildFuncs(t, list("package:p/a.dart#one", 1, ""), list("package:p/a.dart#two", 2, ""), list("package:p/a.dart#none", 0, ""),
		list("package:p/a.dart#pass", 1, "pass"), grow)
	for id, want := range map[string]bool{"package:p/a.dart#one": true, "package:p/a.dart#two": false, "package:p/a.dart#none": false, "package:p/a.dart#pass": false} {
		var alloc *sg.Value
		for _, in := range fns[id].Blocks[0].Instrs {
			if in.Op == ir.OpAlloc {
				alloc = in.Dsts[0]
			}
		}
		if got := (&seqKeeper{}).singleElement(alloc); got != want {
			t.Errorf("%s: singleElement = %v, want %v", id, got, want)
		}
	}
}

// delegate names the one candidate of a call of a function value only when the candidates are all it may reach.
func TestDelegateValuePartial(t *testing.T) {
	fn := &sg.Func{}
	call := func(limit string) *sg.Instr {
		return &sg.Instr{Callee: &ir.Callee{Kind: ir.CalleeValue, ValueLimit: limit}, CandidateFns: []*sg.Func{fn}, Candidates: []ir.FuncID{"f"}}
	}
	if delegate(call("")) != fn {
		t.Fatal("a complete single candidate is the delegate")
	}
	if delegate(call(ir.ValuePartial)) != nil {
		t.Fatal("a partial candidate set is not the delegate")
	}
}
