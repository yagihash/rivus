package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure whose calls bind what it captured (coveredByCalls) or that is passed to functions of the project which call it
// (coveredByCarried) is applied by those calls, not where it is made. noteAppliedByCalls records which calls: they are the
// real calls that reach the closure, and the graph of the flow layer says, on the edge of each, which make_closure it was
// followed with (edge_contexts). A closure that is applied where it is made (assumed_call) or by a model has no such call.
// The record is only read after Run, for the graph; the analysis does not read it.

// noteAppliedByCalls records the calls that apply the closure made at mk. reached are the calls the closure is passed to
// (coveredByCarried); the calls of function values that bind what it captured to the values of mk come from the index.
// Not for an analysis with function values given (funcspec.go), nor for Dart (its edges are those of the cells).
func (s *state) noteAppliedByCalls(mk *sg.Instr, fn *sg.Func, reached map[*sg.Instr]bool) {
	if s.spec != nil || ir.LangOf(ir.FuncID(fn.ID)) == ir.LangDart {
		return
	}
	if _, done := s.eng.appliedBy.Load(mk); done {
		return // the calls are decided by the form of the program: the same each time
	}
	var calls []*sg.Instr
	for c := range reached {
		calls = append(calls, c)
	}
	if idx := s.eng.closureCallIndex()[ir.FuncID(fn.ID)]; idx != nil {
		for site, bound := range idx.sites {
			if !reached[site] && bound != nil && sameValues(bound, mk.Args) {
				calls = append(calls, site)
			}
		}
	}
	s.eng.appliedBy.Store(mk, calls)
}

// AppliedBy are, after Run, for each make_closure instruction, the calls that apply the closure it makes (sorted by position).
// An instruction that was also applied where it is made (assumed_call) has none: what the analysis did there is not one call.
func (e *Engine) AppliedBy() map[*sg.Instr][]*sg.Instr {
	assumed := e.AssumedCalls()
	out := map[*sg.Instr][]*sg.Instr{}
	e.appliedBy.Range(func(k, v any) bool {
		mk := k.(*sg.Instr)
		if _, both := assumed[mk]; !both && len(v.([]*sg.Instr)) > 0 {
			calls := append([]*sg.Instr(nil), v.([]*sg.Instr)...)
			sort.Slice(calls, func(i, j int) bool {
				a, b := calls[i].Pos, calls[j].Pos
				if a.File != b.File {
					return a.File < b.File
				}
				return a.Offset < b.Offset
			})
			out[mk] = calls
		}
		return true
	})
	return out
}
