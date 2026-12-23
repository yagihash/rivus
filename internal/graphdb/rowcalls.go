package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// calledRows are the rows of calls of the callee, and of the implementations without a body that a call through an
// interface may reach (the analysis applies theirs).
func calledRows(rules *model.Rules, in *sg.Instr) []model.CallRowAt {
	rows := rules.CallRowsOf(in.Callee.Symbol)
	if in.ThroughMethod() {
		ids := in.Candidates
		if in.StaticID != "" {
			ids = []ir.FuncID{in.StaticID}
		}
		for _, name := range rules.ImplCallNames(in.Callee.Symbol, ids) {
			rows = append(rows[:len(rows):len(rows)], rules.CallRowsOf(name)...)
		}
	}
	return rows
}

// rowCallbacks gives the functions that the rows of `calls` of the models of the callee run: the function (or the
// closure made right there) that the call gives at the place a row names. The library function has no body in the
// project, so the call of it is where the edge to the function it runs is drawn, as for the methods of the standard library
// that the extractor says (Callee.Implicit). A row that names a method of an operand (on) gives the methods that the
// analysis calls (on tells them). A row that names a method without on (Rust trait) is not here: the implementations are
// found by the analysis, not by the call. all is false when a row names a function value that cannot be told (a
// parameter, a field), and missing is true when a row with on names a method that was not found: in both, the call may
// run more than ids.
func rowCallbacks(rules *model.Rules, on *taint.OnCalls, in *sg.Instr) (ids []ir.FuncID, all, missing bool) {
	if rules == nil || in.Callee == nil || in.Callee.Symbol == "" {
		return nil, false, false
	}
	rows := calledRows(rules, in)
	if len(rows) == 0 {
		return nil, false, false
	}
	all = true
	seen := map[ir.FuncID]bool{}
	for _, r := range rows {
		row := r.Row()
		if row.On != "" {
			found, ok := on.Callees(in, row)
			if !ok {
				all, missing = false, true
			}
			for _, id := range found {
				if !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
			continue
		}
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
		if taint.NoFunctionGiven(in.CallArgs(), sel, v) {
			continue // no function is given: the call runs none for this row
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
	return ids, all, missing
}
