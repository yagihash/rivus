package taint

import "github.com/yagihash/rivus/internal/sg"

// FuncValues is what the analysis followed at the calls of function values and at the implicit calls of Dart, after Run: the
// one place where the graph (the flow layer of "rivus index -taint" and "rivus analyze -graph") takes it from. The graph that is
// written without the analysis has none of it, and says that the calls are not followed.
type FuncValues struct {
	// Cells are the functions that a call of a function value reads from a cell (sorted); a call with more than
	// ir.ValueEnumerateMost is left out (FuncCellCandidates).
	Cells map[*sg.Instr][]string
	// SpecOnly are, for a call, the functions that only an analysis with function values given found, that the call does not
	// have as candidates (sorted; FuncSpecOnlyCalls).
	SpecOnly map[*sg.Instr][]string
	// Adds are the calls of add of a sync controller with the functions they call (sorted), Moved the calls of listen whose
	// edges are at those adds, and Unordered the adds whose listen is in another method (SyncListenEdges).
	Adds             map[*sg.Instr][]string
	Moved, Unordered map[*sg.Instr]bool
}

// FuncValues reads what the run followed.
func (e *Engine) FuncValues() *FuncValues {
	fv := &FuncValues{Cells: e.FuncCellCandidates()}
	fv.SpecOnly = e.FuncSpecOnlyCalls(fv.Cells)
	fv.Adds, fv.Moved, fv.Unordered = e.SyncListenEdges()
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
	for in := range fv.Moved {
		p.SetListenMoved(in)
	}
}
