package model

import "slices"

// The row of a method itself wins over the row of the interface method that stands for it too (match: implementations),
// one kind of fact at a time: where the method's own row says something of a kind, the copy says nothing of that kind,
// whether it says the same or not; of a kind that the own row does not have, the copy stays. Which file is bundled and
// which is a user's does not matter, since they are rows of different names. The parameters that a function receives are
// decided for each parameter (paramrows.go); the other kinds are decided here.

// preferOwnRows takes out of the index what the copies of match rows say of the kinds that the own row of the method
// says. Fit calls it when the copies are made.
func (r *Rules) preferOwnRows() {
	// What a call gives: a row of value_from of the method itself, or `value_from: none`. A source that no row of a
	// model says (a query's) adds up.
	for sym, rows := range r.CallSources {
		copied := func(s Source) bool { return s.copied == copiedByMatch }
		if setsNone(r.ParamFuncs[sym]) || slices.ContainsFunc(rows, func(s Source) bool { return !copied(s) && s.BySpecificity }) {
			setRows(r.CallSources, sym, slices.DeleteFunc(slices.Clone(rows), copied))
		}
	}
	// Uses. A rule that names the method by its function is not a row of the method: its use adds up with the copy, as it
	// does with the method's own row.
	for sym, rows := range r.Sinks {
		if slices.ContainsFunc(rows, func(s Sink) bool { return !s.byMatch && s.OfRow }) {
			setRows(r.Sinks, sym, slices.DeleteFunc(slices.Clone(rows), func(s Sink) bool { return s.byMatch }))
		}
	}
	// How values pass: moves and `moves: none`, with the checks on them and the calls.
	dropped := false
	for sym, rows := range r.Propagators {
		if !r.ownRowMoves(sym) {
			continue
		}
		var kept []Propagator
		for _, p := range rows {
			switch {
			case !p.byMatch:
				kept = append(kept, p)
			case p.ReadsBody || p.replacing != nil:
				// what `bodies` says is not part of a row: it stays
				kept = append(kept, Propagator{Provenance: p.Provenance, Symbol: p.Symbol, ReadsBody: p.ReadsBody,
					replacing: p.replacing, byMatch: true})
			}
		}
		setRows(r.Propagators, sym, kept)
		dropped = true
	}
	for sym, rows := range r.Sanitizers {
		if r.ownRowMoves(sym) {
			setRows(r.Sanitizers, sym, slices.DeleteFunc(slices.Clone(rows), func(s Sanitizer) bool { return s.byMatch }))
		}
	}
	if dropped {
		r.keptUnits = keptUnits(r.Propagators)
	}
}

// ownRowMoves reports whether a row of the method itself says how values pass through it.
func (r *Rules) ownRowMoves(sym string) bool {
	return slices.ContainsFunc(r.Propagators[sym], func(p Propagator) bool { return !p.byMatch && p.saysWhatItDoes() }) ||
		slices.ContainsFunc(r.Sanitizers[sym], func(s Sanitizer) bool { return !s.byMatch })
}

func setRows[V any](m map[string][]V, sym string, rows []V) {
	if len(rows) == 0 {
		delete(m, sym)
		return
	}
	m[sym] = rows
}
