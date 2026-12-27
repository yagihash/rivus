package taint

import "github.com/yagihash/rivus/internal/sg"

// FuncValues is what the analysis followed at the calls of function values and at the implicit calls of Dart, after Run: the
// one place where the graph (the flow layer of "rivus index -flow" and "rivus analyze -db") takes it from. The graph that is
// written without the analysis has none of it, and says that the calls are not followed.
type FuncValues struct {
	// Cells are the functions that a call of a function value reads from a cell (sorted); a call with more than
	// ir.ValueEnumerateMost is left out (FuncCellCandidates).
	Cells map[*sg.Instr][]string
	// SpecOnly are, for a call, the functions that only an analysis with function values given found, that the call does not
	// have as candidates (sorted; FuncSpecOnlyCalls).
	SpecOnly map[*sg.Instr][]string
	// Adds are the calls of add of a sync controller with the functions they call (sorted), and Unordered the adds that may call
	// more than that (SyncListenEdges; an add with too many listeners is there with no function). The add gets these as edges of the flow layer.
	Adds      map[*sg.Instr][]string
	Unordered map[*sg.Instr]bool
	// Assumed are the closures that were applied where they are made (AssumedCalls): the make_closure instruction and the closure.
	// The graph has the make site as a call of a function value that reaches the closure, an edge of the flow layer.
	Assumed map[*sg.Instr]string
	// AppliedBy are, for a make_closure, the calls that apply the closure (AppliedBy): the edge of each of them to the closure is
	// followed with this closure, which the graph says (edge_contexts).
	AppliedBy map[*sg.Instr][]*sg.Instr
}

// FuncValues reads what the run followed.
func (e *Engine) FuncValues() *FuncValues {
	fv := &FuncValues{Cells: e.FuncCellCandidates()}
	fv.SpecOnly = e.FuncSpecOnlyCalls(fv.Cells)
	fv.Adds, fv.Unordered = e.SyncListenEdges()
	fv.Assumed = e.AssumedCalls()
	fv.AppliedBy = e.AppliedBy()
	return fv
}

// Apply puts what the run followed in the graph that is about to be written. The analysis does not read it again.
func (fv *FuncValues) Apply(p *sg.Program) {
	for in, ids := range fv.Cells {
		p.SetCellCandidates(in, ids)
	}
	for in, ids := range fv.SpecOnly {
		p.SetCallMoreCallees(in, ids)
	}
	for in, ids := range fv.Adds {
		p.SetAddListeners(in, ids, fv.Unordered[in])
	}
	for in, id := range fv.Assumed {
		p.SetAssumedCall(in, id)
	}
	for mk, calls := range fv.AppliedBy {
		p.SetAppliedBy(mk, calls)
	}
}
