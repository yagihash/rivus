package modelfile

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// RulesByExtends are the sources, sinks, sanitizers and propagators that the `extend`s of the file add, each row's by themselves. In
// RuleSet they are in the set of the file that has the row, a bundled one mostly, where nothing says which file asked
// for them: this is what tells the user that theirs meet nothing. It is not for the analysis, which would count them
// twice. A check makes a sanitizer only with the move that it covers, which is the bundled row's, so only the name of
// the sanitizer is said, and of a propagator (reorders, shared_fields, moves, numeric_moves, calls) the name, with the flows and the calls that say which arguments it names. As of a whole row, a row with `match:` stands for functions that are not its name. nil: nothing
// is added.
func (l *Layered) RulesByExtends(file FileID) *model.RuleSet {
	m := l.models[file]
	if m == nil {
		return nil
	}
	// what a part cannot say is refused where the whole row is lowered (RuleSet): the errors here are not for anyone
	lw := &lowering{l: l, m: m}
	for _, rows := range [][]*Row{l.Rows, l.unmet} {
		for _, row := range rows {
			only := Row{ChangeTarget: row.ChangeTarget, Kind: row.Kind}
			for _, p := range row.Parts {
				if p.Extend && p.File == file && row.Language == m.Language {
					only.Parts = append(only.Parts, p)
				}
			}
			if len(only.Parts) > 0 && row.Kind == RowField {
				lw.fieldSources(&only)
				continue
			}
			// a function row beside it: load refuses what an `extend` could add to a type, and nothing judges a marker
			if row.Kind != RowFunction || len(only.Parts) == 0 || slices.ContainsFunc(row.Parts, func(p RowPart) bool { return p.Implementations }) {
				continue
			}
			lw.sources(&only)
			lw.callbacks(&only)
			lw.sinks(&only, false)
			if slices.ContainsFunc(only.Parts, func(p RowPart) bool { return len(p.AddsCheck) > 0 }) {
				lw.rs.Sanitizers = append(lw.rs.Sanitizers, model.Sanitizer{Symbol: row.Name})
			}
			// what lowering puts on the propagator of a function
			if slices.ContainsFunc(only.Parts, func(p RowPart) bool {
				return saysMoves(p.Effects) || len(p.NumericMoves) > 0 || p.Reorders || len(p.SharedFields) > 0
			}) {
				// with the positions that its moves and calls name, for what is said of the arguments that nothing has
				p := model.Propagator{Symbol: row.Name}
				for _, f := range gather(only.Parts, func(e Effects) []Flow { return e.Moves.Flows }) {
					p.Flows = append(p.Flows, f.v.row())
				}
				for _, part := range only.Parts {
					for _, f := range part.NumericMoves {
						p.NumericFlows = append(p.NumericFlows, model.Flow{From: f.From.Text, To: f.To.Text})
					}
				}
				for _, c := range gather(only.Parts, func(e Effects) []Call { return e.Calls }) {
					p.Calls = append(p.Calls, c.v.row())
				}
				lw.rs.Propagators = append(lw.rs.Propagators, p)
			}
		}
	}
	if len(lw.rs.Sources)+len(lw.rs.Sinks)+len(lw.rs.Sanitizers)+len(lw.rs.Propagators) == 0 {
		return nil
	}
	return &lw.rs
}

// RulesByNames are the sinks that the rules of the file name by their function (`used_as: [{function, at}]`), one for
// each place. As with RulesByExtends, a sink of a function that a bundled file has a row of is in the set of that file,
// where nothing says who asked for it: this tells which arguments the user's file names. It is not for the analysis. A
// place that no sink can be at is refused where the rows are lowered. nil: the file names none.
func (l *Layered) RulesByNames(file FileID) *model.RuleSet {
	var rs model.RuleSet
	for _, function := range slices.Sorted(maps.Keys(l.named)) {
		for _, u := range l.named[function] {
			at, why := placeOf(u.at)
			if u.part.File != file || why != "" {
				continue
			}
			if s, why := sinkAt([]sinkPlace{at}); why == "" {
				s.Symbol = function
				rs.Sinks = append(rs.Sinks, s)
			}
		}
	}
	if len(rs.Sinks) == 0 {
		return nil
	}
	return &rs
}
