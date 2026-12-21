package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// edgeContexts writes edge_contexts: for each call the taint analysis applied a closure at (sg.Instr.AppliedBy of its
// make_closure), the edge from that call to the closure is joined to the refs row of the kind closure that is the place the
// closure was made. The analysis recorded the call that applies it; nothing is derived from the shape of the graph, and a
// closure that was applied where it is made, or by a model, has no row. Only rows are added: no edge is moved or removed.
// Called after every function is written (the refs row of a closure may be in a later function than the call).
func (w *writer) edgeContexts(funcs []*sg.Func, callSiteOf map[*sg.Instr]int64) error {
	for _, fn := range funcs {
		owner := w.funcIDs[fn.ID]
		for _, b := range fn.Blocks {
			for _, mk := range b.Instrs {
				if mk.Op != ir.OpMakeClosure || mk.IR == nil || mk.IR.Func == "" || len(mk.AppliedBy) == 0 {
					continue
				}
				pos := mk.Pos
				if pos.File == "" {
					pos.File = fn.Pos.File
				}
				for _, c := range mk.AppliedBy {
					cs, ok := callSiteOf[c]
					if !ok {
						continue
					}
					// the edge of that call to the closure, and the row of the place the closure is made (a row once per place)
					if _, err := w.tx.Exec(`INSERT OR IGNORE INTO edge_contexts(edge_id, ref_id)
						SELECT e.rowid, r.id FROM edges e JOIN funcs t ON t.id = e.to_func
						JOIN refs r ON r.target_func = e.to_func
						WHERE e.callsite_id = ? AND t.fid = ? AND r.owner_func = ? AND r.kind = ? AND r.offset = ? AND r.line = ?`,
						cs, string(mk.IR.Func), owner, RefClosure, pos.Offset, pos.Line); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
