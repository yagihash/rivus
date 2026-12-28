package modelfile

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// numericMoves are the NumericFlows of the propagator of a function: the analysis has no rule for them alone, so the
// row needs `moves: none`, a move that no check covers, or `calls`. It reads the propagator that moves made. A numeric flow has no
// check on it either, so a numeric move to a place that a check reaches is refused.
func (lw *lowering) numericMoves(row *Row) {
	items := gather(row.Parts, func(e Effects) []NumericFlow { return e.NumericMoves })
	if len(items) == 0 {
		return
	}
	checks := gather(row.Parts, func(e Effects) []CheckUse { return e.AddsCheck })
	for _, s := range items {
		for _, c := range checks {
			if whole, part := covers(c.v.At, s.v.To); whole || part {
				lw.no(s.part.Ref, "numeric_moves", "the check at "+c.v.At.Text+" cannot be put on a numeric flow")
			}
		}
	}
	i := slices.IndexFunc(lw.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == row.Name })
	if i < 0 {
		lw.no(items[0].part.Ref, "numeric_moves", "a function needs `moves: none`, a move that no check covers, or `calls` beside them")
		return
	}
	for _, s := range items {
		lw.onlyKnown(s.part.Ref, s.v, "From", "To", "Approximate")
		lw.join(&lw.rs.Propagators[i].Provenance, s.part)
		lw.rs.Propagators[i].NumericFlows = append(lw.rs.Propagators[i].NumericFlows,
			model.Flow{From: s.v.From.Text, To: s.v.To.Text, Approximate: s.v.Approximate, Standard: lw.standard(s.part)})
	}
}
