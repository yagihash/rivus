package graphdb

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// dartImplicit gives the functions that the call of a Dart function of the core libraries (without a body) calls on the
// function values it is given, from the rows of calls of the models (rowCallbacks, as for the other languages). A function
// value that is not exactly known (a parameter, a field, more than a few) makes unknown true, so that the call graph does
// not leave it out in silence, and so does a method of an operand that a row with on names and that was not found. ok is
// false for a function that has no row of calls that names a function value or a method of an operand: a row that names
// a method without on (a Rust trait's) says nothing here, and implicitOf goes on to its other hands, as it does for a function with no row.
func dartImplicit(rules *model.Rules, on *taint.OnCalls, in *sg.Instr) (ids []ir.FuncID, unknown bool, ok bool) {
	if rules == nil || in.Callee == nil {
		return nil, false, false
	}
	named := false
	for _, r := range rules.CallRowsOf(in.Callee.Symbol) {
		if row := r.Row(); row.Method == "" || row.On != "" {
			named = true
		}
	}
	if !named {
		return nil, false, false
	}
	ids, all, _ := rowCallbacks(rules, on, in)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, !all, true
}
