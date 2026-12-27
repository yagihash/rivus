package modelfile

import (
	"cmp"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// Unreceived are the UnruledUses that the user's file of that name says, by line: what the user wrote and no sink comes
// of.
func (l *Layered) Unreceived(file FileID) []model.UnreceivedLabel {
	var out []model.UnreceivedLabel
	for _, u := range l.UnruledUses() {
		if u.Ref.File == file && !file.Bundled {
			out = append(out, model.UnreceivedLabel{Label: u.Label, Line: u.Ref.Line})
		}
	}
	slices.SortFunc(out, func(a, b model.UnreceivedLabel) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Label, b.Label))
	})
	return out
}
