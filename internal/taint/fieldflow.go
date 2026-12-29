package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// flowField is what a flow whose source is a field (`from: arg0.URL`) reads of v, read as a sink that names that field
// reads it (readField). The note of a value that may not be in the field goes to notes, for the hop. The element of a
// parameter that is above the field is extended with the rest of it, as a read of the field in the body would be, so that the
// summary tells a caller which part of the argument moves. A value that is surely in the field is first, so that its hop has
// no note.
func (s *state) flowField(cc *callCtx, from model.Selector, v *sg.Value, notes map[found]*Uncertainty) []found {
	r := fieldReader{symbol: cc.sym, who: "the model of " + cc.sym, what: "the flow", byType: true, standard: cc.standard}
	var sure, unsure []found
	for _, h := range s.readField(cc.in, r, v, strings.ReplaceAll(from.Field, "/", "."), strings.Split(from.Field, "/")) {
		f := h.found
		if len(h.rest) > 0 && f.E.Kind == Param {
			for _, x := range s.appendEnclosing(nil, f.Cell, f.E, "/"+strings.Join(h.rest, "/")) {
				g := f
				g.E, g.Cut = x.E, f.Cut || x.Cut
				sure = append(sure, g)
			}
			continue
		}
		if h.note == nil {
			sure = append(sure, f)
			continue
		}
		notes[f] = h.note
		unsure = append(unsure, f)
	}
	// a value that is both surely in the field and maybe there is the sure one
	for _, f := range sure {
		delete(notes, f)
	}
	return append(sure, unsure...)
}
