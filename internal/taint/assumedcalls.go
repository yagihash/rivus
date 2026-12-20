package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure that is given to another function, stored or returned is applied where it is made, as if it were called there
// (captured, assumed_call). The path of a finding says "call <closure>" at that place, so the graph written after the analysis
// has the edge: the make site is a call of a function value whose callee is the closure, an edge of the flow layer (kind
// "context"). The structure layer cannot say it (where the closure is called is not known by the structure).
//
// Dart is left out: its function values go through the cells (funccells.go), and its edges are those.

// noteAssumedCall records that the closure made at in was applied there. Not for an analysis with function values given
// (funcspec.go): what it finds is dropped, as its notes are.
func (s *state) noteAssumedCall(in *sg.Instr, fn *sg.Func) {
	if s.spec != nil || ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart {
		return
	}
	s.eng.assumedCalls.Store(in, fn.ID)
}

// AssumedCalls are, after Run, the closures that were applied where they are made (assumed_call): the make_closure instruction
// and the ID of the closure. It is for the graph of the flow layer; the analysis does not read it.
func (e *Engine) AssumedCalls() map[*sg.Instr]string {
	out := map[*sg.Instr]string{}
	e.assumedCalls.Range(func(k, v any) bool {
		out[k.(*sg.Instr)] = v.(string)
		return true
	})
	return out
}
