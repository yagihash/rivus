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

// storedData puts the boundary of stored data on the propagator that moves made, so the row needs one. Its `at` is not
// carried over: the analysis notes the call, not a place of it.
func (lw *lowering) storedData(row *Row) {
	i := slices.IndexFunc(lw.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == row.Name })
	for _, s := range gather(row.Parts, valueFrom) {
		if !marksStoredData(s.v) {
			continue
		}
		lw.onlyKnown(s.part.Ref, s.v, "Label", "At", "line")
		if i < 0 && row.Alone {
			continue // the flag left out the moves: nothing is carried that could be marked
		}
		if i < 0 {
			lw.no(s.part.Ref, "value_from", storedRead+" needs `moves: none`, a move that no check covers, or `calls` beside it")
			continue
		}
		lw.join(&lw.rs.Propagators[i].Provenance, s.part)
		lw.rs.Propagators[i].Boundary = model.BoundaryStoredData
	}
}
