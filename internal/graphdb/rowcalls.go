package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// rowCallbacks gives the functions that the rows of `calls` of the models of the callee run: the function (or the
// closure made right there) that the call gives at the place a row names. The library function has no body in the
// project, so the call of it is where the edge to the function it runs is drawn, as for the methods of the standard library
// that the extractor says (Callee.Implicit). A row that names a method (Rust trait) is not here: the implementations are
// found by the analysis, not by the call. all is false when a row names a function value that cannot be told (a
// parameter, a field): the call may run more than ids.
func rowCallbacks(rules *model.Rules, in *sg.Instr) (ids []ir.FuncID, all bool) {
	if rules == nil || in.Callee == nil || in.Callee.Symbol == "" {
		return nil, false
	}
	rows := rules.CallRowsOf(in.Callee.Symbol)
	if len(rows) == 0 {
		return nil, false
	}
	all = true
	seen := map[ir.FuncID]bool{}
	for _, r := range rows {
		row := r.Row()
		if row.Method != "" {
			continue
		}
		sel, err := model.ParseSelector(row.Fn)
		if err != nil {
			all = false
			continue
		}
		var v *sg.Value
		switch {
		case sel.Kind == model.SelRecv:
			v = in.Recv()
		case sel.Kind == model.SelArg && !sel.All && sel.Index < len(in.CallArgs()):
			v = in.CallArgs()[sel.Index]
		}
		cs, ok := sg.ExactBoxedClosures(v)
		if !ok || len(cs) == 0 {
			all = false
			continue
		}
		for _, c := range cs {
			if id := ir.FuncID(c.ID); !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids, all
}
