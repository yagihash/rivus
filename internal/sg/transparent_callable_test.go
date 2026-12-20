package sg

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// `catch_unwind(AssertUnwindSafe(|| ..))` gives the library a wrapper that holds the closure in its field 0 and runs it when it is
// called: the function that the wrapper stands for is the closure it holds, when the one store of field 0 is there to be read.
func TestExactClosuresSeeThroughAssertUnwindSafe(t *testing.T) {
	const wrapper = "std::panic::AssertUnwindSafe"
	build := func(typ ir.TypeID, stores ...ir.Instr) (*Program, *Value) {
		instrs := []ir.Instr{
			{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{0}, Func: "z::f::{closure#0}", Class: ir.ClassFunc},
			{Op: ir.OpAlloc, Dsts: []ir.LocalID{1}, Type: typ, Class: ir.ClassStruct},
		}
		instrs = append(instrs, stores...)
		p, err := Build(ir.MemSource(&ir.Program{Funcs: []*ir.Func{
			{ID: "z::f", Symbol: "z::f", Entry: true, Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassStruct, Type: typ}},
				Blocks: []ir.Block{{Instrs: instrs, Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{1}}}}},
			{ID: "z::f::{closure#0}", Symbol: "z::f::{closure#0}", Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}},
		}}))
		if err != nil {
			t.Fatal(err)
		}
		var w *Value
		for _, in := range p.ByID["z::f"].Blocks[0].Instrs {
			if in.Op == ir.OpAlloc {
				w = in.Dsts[0]
			}
		}
		return p, w
	}
	store := func(field string) ir.Instr {
		return ir.Instr{Op: ir.OpFieldStore, Args: []ir.LocalID{1, 0}, Field: field}
	}

	_, w := build(wrapper, store("0"))
	cs, ok := ExactClosures(w)
	if !ok || len(cs) != 1 || cs[0].ID != "z::f::{closure#0}" {
		t.Fatalf("the wrapper of one closure: %v %v", cs, ok)
	}
	if _, w = build(wrapper); w == nil {
		t.Fatal("no wrapper")
	}
	if _, ok := ExactClosures(w); ok {
		t.Error("a wrapper that holds nothing that is seen is told")
	}
	_, w = build(wrapper, store("0"), store("0"))
	if _, ok := ExactClosures(w); ok {
		t.Error("a wrapper that is stored twice is told")
	}
	// a struct of another type is not a function, whatever it holds
	if _, w = build("z::Holder", store("0")); w == nil {
		t.Fatal("no holder")
	}
	if _, ok := ExactClosures(w); ok {
		t.Error("a struct of the project that holds a closure is a function")
	}
}
