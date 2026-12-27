package modelfile

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// sourcesSetToNone are the places that the user's file says `value_from: none` of, in a row or an `extend`. What a
// replaced row already says to drop (a `value_from` of the built-in row) is not said twice. Whether a source is in fact
// lost depends on the program (a source of a type or of a marker reaches them), which the files do not say.
func (l *Layered) sourcesSetToNone(file FileID, replaced []model.ReplacedRow) []model.RowName {
	var out []model.RowName
	for _, row := range l.Rows {
		name := model.RowName{Language: row.Language, Name: row.Name}
		none := slices.ContainsFunc(row.Parts, func(p RowPart) bool { return p.File == file && p.ValueFromNone > 0 })
		said := slices.ContainsFunc(replaced, func(r model.ReplacedRow) bool {
			return r.RowName == name && slices.ContainsFunc(r.Dropped, func(f string) bool { return strings.HasPrefix(f, "value_from ") })
		})
		if none && !said && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// extendedRows are the built-in rows to which an `extend` of the user's file adds what can take findings away: a check
// that the row does not add itself, or moves where the row says none, which puts what is written in the place of what
// the analysis assumes of the function. An `extend` of a row of the user's takes nothing from what rivus ships.
func (l *Layered) extendedRows(file FileID) []model.ExtendedRow {
	var out []model.ExtendedRow
	for _, row := range l.Rows {
		if !slices.ContainsFunc(row.Parts, func(p RowPart) bool { return p.File.Bundled && !p.Extend }) {
			continue
		}
		shipped := map[string]bool{} // the checks, canonical
		moved := false
		for _, p := range row.Parts {
			if !p.File.Bundled {
				continue
			}
			moved = moved || saysMoves(p.Effects)
			for _, c := range p.AddsCheck {
				shipped[canonical(c)] = true
			}
		}
		add := model.ExtendedRow{RowName: model.RowName{Language: row.Language, Name: row.Name}}
		for _, p := range row.Parts {
			if p.File != file || !p.Extend {
				continue
			}
			add.Moves = add.Moves || !moved && saysMoves(p.Effects)
			for _, c := range p.AddsCheck {
				if !shipped[canonical(c)] {
					add.Checks = appendNew(add.Checks, c.Label)
				}
			}
		}
		if !add.Moves && len(add.Checks) == 0 {
			continue
		}
		// A function and a type of one name are two rows, next to each other, and one name here.
		if n := len(out); n > 0 && out[n-1].RowName == add.RowName {
			out[n-1].Moves = out[n-1].Moves || add.Moves
			out[n-1].Checks = appendNew(out[n-1].Checks, add.Checks...)
			continue
		}
		out = append(out, add)
	}
	return out
}

// extendedRules are the checks that an `extend` of the user's file makes a built-in rule hide on.
func (l *Layered) extendedRules(file FileID) []model.RuleCheck {
	var out []model.RuleCheck
	for _, r := range l.Rules {
		base := r.From[0]
		if !base.File.Bundled {
			continue
		}
		var shipped []Hiding
		var added []string // by the file
		for _, e := range l.ruleFiles[base.File].Rules {
			if rule, ok := e.(*Rule); ok && rule.line() == base.Line {
				shipped = HidingChecks(rule.NotReported, rule.AlsoReport)
			}
		}
		for _, ref := range r.From[1:] {
			if ref.File != file {
				continue
			}
			for _, e := range l.ruleFiles[file].Rules {
				if x, ok := e.(*ExtendRule); ok && x.Target == r.ID && x.line() == ref.Line {
					added = appendNew(added, x.NotReported...)
				}
			}
		}
		for _, h := range r.Hiding() {
			had := slices.ContainsFunc(shipped, func(s Hiding) bool { return s.Check == h.Check && s.Written == h.Written })
			if !had && slices.Contains(added, h.Check) {
				out = append(out, model.RuleCheck{Rule: r.ID, Check: h.Check})
			}
		}
	}
	return out
}
