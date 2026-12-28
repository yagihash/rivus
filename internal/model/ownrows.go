package model

import "slices"

// The row of a method itself wins over the row of the interface method that stands for it too (match: implementations),
// one kind of fact at a time: where the method's own row says something of a kind, the copy says nothing of that kind,
// whether it says the same or not; of a kind that the own row does not have, the copy stays. Which file is bundled and
// which is a user's does not matter, since they are rows of different names. The parameters that a function receives are
// decided for each parameter (paramrows.go); the other kinds are decided here.

// preferOwnRows takes out of the index what the copies of match rows say of the kinds that the own row of the method
// says, and counts what the users' rows lose by it. Fit calls it when the copies are made.
func (r *Rules) preferOwnRows() {
	t := tally{}
	// Where a parameter comes from is not taken out of the index but passed over (Overridden); it is only counted here.
	for sym, rows := range r.ParamFuncs {
		for i := range rows {
			if s := &rows[i]; s.copied == copiedByMatch {
				by, kept := s.outrankedBy(rows, r.CallSources[sym])
				t.count(s.of, FactValueFrom, sym, by, kept)
			}
		}
	}
	// What a call gives: a row of value_from of the method itself, or `value_from: none`. A source that no row of a
	// model says (a query's) adds up.
	for sym, rows := range r.CallSources {
		copied := func(s Source) bool { return s.copied == copiedByMatch }
		var by winners
		for _, s := range r.ParamFuncs[sym] {
			if setsNone([]Source{s}) {
				by.add(s.of)
			}
		}
		for _, s := range rows {
			if !copied(s) && s.BySpecificity {
				by.add(s.of)
			}
		}
		for _, s := range rows {
			if copied(s) {
				t.lose(s.of, FactValueFrom, sym, by)
			}
		}
		if by.any() {
			setRows(r.CallSources, sym, slices.DeleteFunc(slices.Clone(rows), copied))
		}
	}
	// Uses. A rule that names the method by its function is not a row of the method: its use adds up with the copy, as it
	// does with the method's own row.
	for sym, rows := range r.Sinks {
		var by winners
		for _, s := range rows {
			if !s.of.byMatch() && s.OfRow {
				by.add(s.of)
			}
		}
		for _, s := range rows {
			if s.of.byMatch() {
				t.lose(s.of, FactUsedAs, sym, by)
			}
		}
		if by.any() {
			setRows(r.Sinks, sym, slices.DeleteFunc(slices.Clone(rows), func(s Sink) bool { return s.of.byMatch() }))
		}
	}
	// How values pass: moves and `moves: none`, with the checks on them and the calls.
	dropped := false
	for sym, rows := range r.Propagators {
		by := r.ownRowMoves(sym)
		for _, p := range rows {
			if p.of.byMatch() && p.saysWhatItDoes() {
				t.lose(p.of, FactMoves, sym, by)
			}
		}
		if !by.any() {
			continue
		}
		var kept []Propagator
		for _, p := range rows {
			switch {
			case !p.of.byMatch():
				kept = append(kept, p)
			case p.ReadsBody || p.replacing != nil:
				// what `bodies` says is not part of a row: it stays
				kept = append(kept, Propagator{Provenance: p.Provenance, Symbol: p.Symbol, ReadsBody: p.ReadsBody,
					replacing: p.replacing, of: p.of})
			}
		}
		setRows(r.Propagators, sym, kept)
		dropped = true
	}
	for sym, rows := range r.Sanitizers {
		by := r.ownRowMoves(sym)
		for _, s := range rows {
			if s.of.byMatch() {
				// a check stands on a move of the row, which goes with it
				t.lose(s.of, FactMoves, sym, by)
				t.lose(s.of, FactAddsCheck, sym, by)
			}
		}
		if by.any() {
			setRows(r.Sanitizers, sym, slices.DeleteFunc(slices.Clone(rows), func(s Sanitizer) bool { return s.of.byMatch() }))
		}
	}
	if dropped {
		r.keptUnits = keptUnits(r.Propagators)
	}
	r.outranked = t.rows()
}

// ownRowMoves are the sides of the rows of the method itself that say how values pass through it.
func (r *Rules) ownRowMoves(sym string) winners {
	var by winners
	for _, p := range r.Propagators[sym] {
		if !p.of.byMatch() && p.saysWhatItDoes() {
			by.add(p.of)
		}
	}
	for _, s := range r.Sanitizers[sym] {
		if !s.of.byMatch() {
			by.add(s.of)
		}
	}
	return by
}

func setRows[V any](m map[string][]V, sym string, rows []V) {
	if len(rows) == 0 {
		delete(m, sym)
		return
	}
	m[sym] = rows
}
