package modelfile

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// storedRead is the label of a value read from a datastore.
const storedRead = "store.read"

// marksStoredData says whether an item of value_from is store.read with no `store`. It gives the value no origin: it
// only marks the call of the function as one that moves data between the code and a store. With a `store` it is the
// read of a place, which the rule set cannot say.
func marksStoredData(u SourceUse) bool { return u.Label == storedRead && u.Store == nil }

// propagatorOf is the propagator that moves made of the row, -1 where there is none, for what has to stand on one. lost
// is true where that is the flag's doing: the row is Alone and no `extend` says how it moves, so what needs a move is
// left out. A model made for it would stand for the whole call, and take away what an unread call passes on.
func (lw *lowering) propagatorOf(row *Row) (i int, lost bool) {
	i = slices.IndexFunc(lw.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == row.Name })
	return i, row.Alone && !slices.ContainsFunc(row.Parts, func(p RowPart) bool { return saysMoves(p.Effects) })
}

// storedData puts the boundary of stored data on the propagator that moves made, so the row needs one. Its `at` is not
// carried over: the analysis notes the call, not a place of it.
func (lw *lowering) storedData(row *Row) {
	i, lost := lw.propagatorOf(row)
	for _, s := range gather(row.Parts, valueFrom) {
		if !marksStoredData(s.v) {
			continue
		}
		lw.onlyKnown(s.part.Ref, s.v, "Label", "At", "line")
		if lost {
			continue
		}
		if i < 0 {
			lw.no(s.part.Ref, "value_from", storedRead+" needs `moves: none`, a move that no check covers, or `calls` beside it")
			continue
		}
		lw.join(&lw.rs.Propagators[i].Provenance, s.part)
		lw.rs.Propagators[i].Boundary = model.BoundaryStoredData
	}
}
