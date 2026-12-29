package modelfile

import "github.com/yagihash/rivus/internal/model"

// The keys that say how a value moves: those of a flow beside its ends, and `calls`. The rule set has a key of the same
// meaning for each of them (Flow.row, Call.row); context_dependent is not one of them, since the caveat of a check says
// it (lowering.moves).

// flow is one flow of a row with its keys.
func (lw *lowering) flow(f said[Flow]) model.Flow {
	lw.onlyKnown(f.part.Ref, f.v, "From", "To", "Alias", "KeepShape", "ThroughPointer", "IntoHeld", "SameShape",
		"SameShapeIfTarget", "Bare", "Channel", "ErrorOperands", "Approximate")
	return f.v.row()
}

// calls are the calls of a row, and the parts that say them.
// CallRows are the rows of calls of the row in use.
func (r *Row) CallRows() []model.CallRow {
	var out []model.CallRow
	for _, c := range gather(r.Parts, func(e Effects) []Call { return e.Calls }) {
		out = append(out, c.v.row())
	}
	return out
}

func (lw *lowering) calls(row *Row) ([]model.CallRow, []RowPart) {
	var parts []RowPart
	for _, c := range gather(row.Parts, func(e Effects) []Call { return e.Calls }) {
		lw.onlyKnown(c.part.Ref, c.v, "FunctionAt", "Method", "With", "Params", "ReturnTo", "Mode", "CheckedBy")
		parts = append(parts, c.part)
	}
	return row.CallRows(), parts
}
