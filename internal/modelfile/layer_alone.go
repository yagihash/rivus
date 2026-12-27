package modelfile

import "slices"

// leaveOutUnmoved takes out of a function's row that is Alone what stands on a move that no `extend` says: a check that
// no move of the row reaches, and, where the row says nothing that makes a propagator, the keys that need one. A model
// made for one of them alone would stand for the whole call, and what a call that is not read passes on to its results,
// and notes, would be lost. Each is listed as unused.
func (l *Layered) leaveOutUnmoved(row *Row) {
	unused := func(p *RowPart, key string) {
		l.Unused = append(l.Unused, Unused{ChangeTarget: row.ChangeTarget, Ref: p.Ref, Key: key, Why: ExcludedByFlag})
	}
	for i := range row.Parts {
		p := &row.Parts[i]
		n := len(p.AddsCheck)
		p.AddsCheck = slices.DeleteFunc(slices.Clone(p.AddsCheck), func(c CheckUse) bool {
			return !slices.ContainsFunc(row.Parts, func(q RowPart) bool { return movesTo(q.Effects, c.At) })
		})
		if len(p.AddsCheck) < n {
			unused(p, "adds_check")
		}
		if len(p.AddsCheck) == 0 {
			p.AddsCheck = nil
		}
	}
	if propagates(row.Parts) {
		return
	}
	for i := range row.Parts {
		p := &row.Parts[i]
		if slices.ContainsFunc(p.ValueFrom, marksStoredData) {
			p.ValueFrom = slices.DeleteFunc(slices.Clone(p.ValueFrom), marksStoredData)
			unused(p, "value_from")
		}
		if p.NumericMoves != nil {
			p.NumericMoves = nil
			unused(p, "numeric_moves")
		}
		if p.Reorders {
			p.Reorders = false
			unused(p, "reorders")
		}
		if p.SharedFields != nil {
			p.SharedFields = nil
			unused(p, "shared_fields")
		}
	}
}

// movesTo says whether a move of the effects writes to the place of a check, or to a part of it.
func movesTo(e Effects, at Position) bool {
	to := func(p Position) bool { whole, part := covers(at, p); return whole || part }
	return slices.ContainsFunc(e.Moves.Flows, func(f Flow) bool { return to(f.To) }) ||
		slices.ContainsFunc(e.Calls, func(c Call) bool { return c.ReturnTo != nil && to(*c.ReturnTo) })
}

// propagates says whether the parts of a row make a propagator: `moves: none`, `calls`, or a move that no check covers.
func propagates(parts []RowPart) bool {
	checked := func(to Position) bool {
		return slices.ContainsFunc(parts, func(p RowPart) bool {
			return slices.ContainsFunc(p.AddsCheck, func(c CheckUse) bool { whole, _ := covers(c.At, to); return whole })
		})
	}
	return slices.ContainsFunc(parts, func(p RowPart) bool {
		return p.Moves.None || len(p.Calls) > 0 ||
			slices.ContainsFunc(p.Moves.Flows, func(f Flow) bool { return !checked(f.To) })
	})
}
