package modelfile

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// Removals are what the user's file takes out of the bundled files, or may: what it cancels and replaces (Cancelled and
// Overridden), and what it adds or says is no source. A row that several files of the user's replace is said of each of
// them, with what none of them says.
func (l *Layered) Removals(file FileID) model.Removals {
	var out model.Removals
	by := func(refs []Ref) bool {
		return slices.ContainsFunc(refs, func(r Ref) bool { return r.File == file })
	}
	for _, c := range l.Cancelled {
		switch {
		case !by(c.By):
		case c.Language == "": // a rule
			out.CancelledRules = append(out.CancelledRules, c.Name)
		default:
			out.CancelledRows = append(out.CancelledRows, model.RowName{Language: c.Language, Name: c.Name})
		}
	}
	for _, o := range l.Overridden {
		if !by(o.By) {
			continue
		}
		name := model.RowName{Language: o.Language, Name: o.Name}
		// A function and a type of one name are two overrides, next to each other, and one name here.
		if n := len(out.ReplacedRows); n == 0 || out.ReplacedRows[n-1].RowName != name {
			out.ReplacedRows = append(out.ReplacedRows, model.ReplacedRow{RowName: name})
		}
		last := &out.ReplacedRows[len(out.ReplacedRows)-1]
		last.Dropped = appendNew(last.Dropped, o.Dropped...)
	}
	out.ExtendedRows = l.extendedRows(file)
	out.ExtendedRules = l.extendedRules(file)
	out.RemovedSources = l.sourcesSetToNone(file, out.ReplacedRows)
	return out
}
