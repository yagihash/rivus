package sg

import "github.com/yagihash/rivus/internal/ir"

// SetAddListeners gives a call of StreamController.add the functions that it calls: the listeners of a sync controller
// (internal/taint, SyncListenEdges). unordered says that the listen is in another method, so that it is not known to come before
// the add. It is for the graph that is written after the analysis; the analysis does not read it.
func (p *Program) SetAddListeners(in *Instr, ids []string, unordered bool) {
	in.ListenerUnordered = unordered
	in.ListenerIDs = in.ListenerIDs[:0]
	for _, id := range ids {
		in.ListenerIDs = append(in.ListenerIDs, ir.FuncID(id))
	}
}
