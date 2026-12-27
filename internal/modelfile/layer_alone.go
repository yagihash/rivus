package modelfile

import "slices"

// leaveOutUnmoved takes out of a function's row that is Alone what stands on a move that no `extend` says, and lists
// each as unused (dropUnmoved).
func (l *Layered) leaveOutUnmoved(row *Row) {
	for _, p := range row.Parts {
		row.unmoved = append(row.unmoved, p.AddsCheck...)
	}
	dropUnmoved(row.Parts, func(ref Ref, key string) {
		l.Unused = append(l.Unused, Unused{ChangeTarget: row.ChangeTarget, Ref: ref, Extend: true, Key: key, Why: ExcludedByFlag})
	})
}

// dropUnmoved takes out of the parts what stands on a move that they do not say: a check that no move of theirs
// reaches, and, where they say nothing that makes a propagator, the keys that need one. A model made for one of them
// alone would stand for the whole call, and what a call that is not read passes on to its results, and notes, would be
// lost. It is asked of the row, and again of the share of each file, whose moves may be fewer.
func dropUnmoved(parts []RowPart, dropped func(Ref, string)) {
	for i := range parts {
		p := &parts[i]
		n := len(p.AddsCheck)
		p.AddsCheck = slices.DeleteFunc(slices.Clone(p.AddsCheck), func(c CheckUse) bool {
			return !slices.ContainsFunc(parts, func(q RowPart) bool { return movesTo(q.Effects, c.At) })
		})
		if len(p.AddsCheck) < n {
			dropped(p.Ref, "adds_check")
		}
		if len(p.AddsCheck) == 0 {
			p.AddsCheck = nil
		}
	}
	if propagates(parts) {
		return
	}
	for i := range parts {
		p := &parts[i]
		if slices.ContainsFunc(p.ValueFrom, marksStoredData) {
			p.ValueFrom = slices.DeleteFunc(slices.Clone(p.ValueFrom), marksStoredData)
			dropped(p.Ref, "value_from")
		}
		if p.NumericMoves != nil {
			p.NumericMoves = nil
			dropped(p.Ref, "numeric_moves")
		}
		if p.Reorders {
			p.Reorders = false
			dropped(p.Ref, "reorders")
		}
		if p.SharedFields != nil {
			p.SharedFields = nil
			dropped(p.Ref, "shared_fields")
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
