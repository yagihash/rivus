package probe

import (
	"maps"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

func TestStripRowedTakesOutOnlyWhatARowStandsFor(t *testing.T) {
	call := func(c ir.Callee) []ir.Block { return []ir.Block{{Instrs: []ir.Instr{{Op: ir.OpCall, Callee: &c}}}} }
	p := &ir.Program{Funcs: []*ir.Func{
		{ID: "p.F", Symbol: "p.F", Blocks: call(ir.Callee{Kind: ir.CalleeDynamic, Symbol: "(q.I).M", Candidates: []ir.FuncID{"(q.T).M"}})},
		// a closure of a probed package has no row that dropOwnRows takes, and is read
		{ID: "p.F$1"},
		{ID: "q.Rowed", Symbol: "q.Rowed", Blocks: call(ir.Callee{Kind: ir.CalleeStatic, Symbol: "fmt.Sprint", Implicit: []ir.FuncID{"(q.T).String"}})},
		{ID: "q.Rowless", Symbol: "q.Rowless"},
		{ID: "q.Kept", Symbol: "q.Kept"},
		{ID: "(q.T).M", Symbol: "(q.T).M"},
		{ID: "(q.T).String", Symbol: "(q.T).String"},
		// the wrappers of a method value and a method expression have the symbol of the method
		{ID: "(q.T).Rowed$bound", Symbol: "q.Rowed"},
		{ID: "(q.T).Rowed$thunk", Symbol: "q.Rowed"},
	}}
	rules := &model.Rules{Propagators: map[string][]model.Propagator{}}
	for _, s := range []string{"p.F$1", "q.Rowed", "q.Kept", "(q.T).M", "(q.T).String"} {
		rules.Propagators[s] = []model.Propagator{{Symbol: s}}
	}
	rules.Propagators["q.Kept"][0].FlowsUnlessBody = true
	src := ir.MemSource(p)
	stripped := stripRowed(src, rules, []target{{pkg: "p"}})
	if want := map[ir.FuncID]string{"q.Rowed": "q.Rowed"}; !maps.Equal(stripped, want) {
		t.Errorf("stripped %v, want %v", stripped, want)
	}
	var left []ir.FuncID
	ir.Walk(src, func(_ ir.Ref, f *ir.Func) { left = append(left, f.ID) })
	if want := []ir.FuncID{"p.F", "p.F$1", "q.Rowless", "q.Kept", "(q.T).M", "(q.T).String", "(q.T).Rowed$bound", "(q.T).Rowed$thunk"}; !slices.Equal(left, want) {
		t.Errorf("left %v, want %v", left, want)
	}
}
