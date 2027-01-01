package probe

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// onlyWithOwnRows is why a flow that a row says is not held against it: the bodies alone do not show it, and they do
// with the other rows of the package, as a flow does that a later call writes through a pointer that was kept.
const onlyWithOwnRows = "found only with the built-in rows of its own package"

// ownRowsUnknown is why, when the run with those rows did not tell.
const ownRowsUnknown = "not in the bodies alone, and the run with the rows of the package was cut short"

// dropOwnRows takes from the rules the built-in rows that say where data goes (propagators and sanitizers) of the
// functions with a body in the packages of the targets, so that the bodies alone answer for what the rows are held
// against. The rows of other packages stay, and so do those of a function without a body (assembly, a method of an
// interface), which nothing else says: kept are the loaded functions without a body that have one. Rows of sinks and
// sources stay too: they say what a call means, which no body says.
//
// dropped says whether the rules lost a row.
func dropOwnRows(r *model.Rules, bodiless []string, code ir.Source, targets []target) (dropped bool, kept []string, err error) {
	probed := map[string]bool{}
	for _, t := range targets {
		if t.pkg != "" {
			probed[t.pkg] = true
		}
	}
	rowed := func(id string) bool {
		return probed[model.UnitOf(id)] && (len(r.Propagators[id]) > 0 || len(r.Sanitizers[id]) > 0)
	}
	for _, id := range bodiless {
		if rowed(id) {
			kept = append(kept, id)
		}
	}
	// the names of the converted code are those that the rows have after Fit (instances, aliases)
	err = code.Each(func(_ ir.Ref, f *ir.Func) error {
		if id := string(f.ID); len(f.Blocks) > 0 && rowed(id) {
			delete(r.Propagators, id)
			delete(r.Sanitizers, id)
			dropped = true
		}
		return nil
	})
	slices.Sort(kept)
	return dropped, kept, err
}

// checkWithOwnRows looks again at the flows of f that are not in the body: one that full, the analysis with the rows
// of the package, finds is not a disagreement with the row that says it.
func checkWithOwnRows(f *FuncReport, full body) {
	for i, e := range f.Entries {
		if e.Verdict != NotInBody {
			continue
		}
		to := flow{e.From, e.To}
		var reason string
		switch {
		case full.flows[to] || full.unconfirmed[to] != "" || full.doubted[to]:
			reason = onlyWithOwnRows
		case full.why != "":
			reason = ownRowsUnknown
		default:
			continue
		}
		f.Entries[i] = Entry{From: e.From, To: e.To, Verdict: CannotConfirm, FieldsOnly: e.FieldsOnly, Reason: reason}
	}
}
