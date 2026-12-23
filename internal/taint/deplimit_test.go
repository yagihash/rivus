package taint

import (
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A helper of a dependency calls what it is passed from closures of its own, as a span or a zone does, so no caller can
// be told which of its parameters is called. Over the candidate limit the helper has one note of its own, whatever the
// number of calls in it; under the limit it has none.
func TestCandidateLimitInDependencyIsSaidOnce(t *testing.T) {
	for _, n := range []int{ir.ValueEnumerateMost, ir.ValueEnumerateMost + 1} {
		// dep::trace(f) makes a closure that holds f, and the closure calls it twice
		inner := &ir.Func{
			ID: "d::trace::in", Symbol: "d::trace::in", Dep: true, Params: []ir.Param{{Name: "f", Captured: true}},
			Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassStruct}, {Class: ir.ClassStruct}},
			Blocks: []ir.Block{{Instrs: []ir.Instr{
				{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
				{Op: ir.OpCall, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeValue}, Pos: ir.Pos{Line: 2}},
				{Op: ir.OpCall, Dsts: []ir.LocalID{2}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeValue}, Pos: ir.Pos{Line: 3}},
			}, Term: ir.Term{Kind: ir.TermReturn}}},
			Roots: []ir.BlockID{0},
		}
		trace := &ir.Func{
			ID: "d::trace", Symbol: "d::trace", Dep: true, Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassFunc}}, Params: []ir.Param{{Name: "f"}},
			Blocks: []ir.Block{{Instrs: []ir.Instr{
				{Op: ir.OpParam, Index: 0, Dsts: []ir.LocalID{0}},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Func: inner.ID},
				{Op: ir.OpCall, Args: []ir.LocalID{1}, Callee: &ir.Callee{Kind: ir.CalleeValue}},
			}, Term: ir.Term{Kind: ir.TermReturn}}},
			Roots: []ir.BlockID{0},
		}
		funcs := []*ir.Func{trace, inner}
		for i := 0; i < n; i++ {
			name := "m::c" + strconv.Itoa(i)
			closure := ir.FuncID(name + "::cl")
			funcs = append(funcs, &ir.Func{ID: closure, Symbol: string(closure), Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0}},
				&ir.Func{
					ID: ir.FuncID(name), Symbol: name, Entry: true, Locals: []ir.Local{{Class: ir.ClassFunc}},
					Blocks: []ir.Block{{Instrs: []ir.Instr{
						{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{0}, Func: closure},
						{Op: ir.OpCall, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: trace.ID, Symbol: string(trace.ID)}},
					}, Term: ir.Term{Kind: ir.TermReturn}}},
					Roots: []ir.BlockID{0},
				})
		}
		prog := &ir.Program{Funcs: funcs}
		if err := prog.Validate(); err != nil {
			t.Fatal(err)
		}
		g, err := sg.Build(ir.MemSource(prog))
		if err != nil {
			t.Fatal(err)
		}
		rules := &model.Rules{Sinks: map[string][]model.Sink{}}
		st := sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules)
		res := New(g, ir.NewStreamTexts(prog), st, rules, DefaultOptions()).Run()
		var told []*Uncertainty
		for _, u := range res.Uncertainties {
			if strings.HasPrefix(u.Detail, "candidate_limit:") {
				told = append(told, u)
			}
		}
		if n <= ir.ValueEnumerateMost {
			if len(told) != 0 {
				t.Errorf("%d functions passed: %d notes, want none: %s", n, len(told), told[0].Detail)
			}
			continue
		}
		if len(told) != 1 {
			t.Fatalf("%d functions passed: %d notes, want 1", n, len(told))
		}
		u := told[0]
		if u.Kind != KindDepthLimit || !u.Dependency || !strings.Contains(u.Func, "d::trace::in") ||
			!strings.Contains(u.Detail, "33 functions are passed to") || !strings.Contains(u.Detail, "[2 such calls") || u.Position.Line != 2 {
			t.Errorf("note: kind %s, dependency %v, func %s, line %d: %s", u.Kind, u.Dependency, u.Func, u.Position.Line, u.Detail)
		}
	}
}
