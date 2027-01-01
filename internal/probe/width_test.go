package probe

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A batch takes the targets that add about the same to what the initializers reach, counted in instructions.
func TestTheWidthOfABatch(t *testing.T) {
	fn := func(id string, instrs int, callees ...string) *ir.Func {
		b := ir.Block{Term: ir.Term{Kind: ir.TermReturn}}
		call := func(id string) {
			b.Instrs = append(b.Instrs, ir.Instr{Op: ir.OpCall, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: ir.FuncID(id), Symbol: id}})
		}
		for _, c := range callees {
			call(c)
		}
		for len(b.Instrs) < instrs {
			call("not.read")
		}
		return &ir.Func{ID: ir.FuncID(id), Symbol: id, Blocks: []ir.Block{b}}
	}
	// the base is 160 instructions, so a batch may always add 10
	graph, err := sg.Build(ir.MemSource(&ir.Program{Funcs: []*ir.Func{
		fn("p.init", 160),
		fn("p.f", 100), fn("p.e", 20), fn("p.d", 20), fn("p.c", 3), fn("p.b", 2), fn("p.a", 1),
		// what two targets of a batch share is counted once
		fn("p.big", 40), fn("p.g", 1, "p.big"), fn("p.h", 2, "p.big"),
	}}))
	if err != nil {
		t.Fatal(err)
	}
	var targets []target
	for _, s := range []string{"p.a", "p.b", "p.c", "p.d", "p.e", "p.f", "p.g", "p.h"} {
		targets = append(targets, target{symbol: s, pkg: "p"})
	}
	var got [][]string
	for _, b := range batchesOf(graph, targets, false) {
		var symbols []string
		for _, one := range b.targets {
			symbols = append(symbols, one.symbol)
		}
		got = append(got, symbols)
	}
	// d and e: twice what the first adds; g and h: 43 with what they share counted once; f alone
	want := [][]string{{"p.a", "p.b", "p.c"}, {"p.d", "p.e"}, {"p.g", "p.h"}, {"p.f"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("batches %q, want %q", got, want)
	}
}
