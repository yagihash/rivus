package modelfile

import (
	"cmp"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// Idle are the lines of the user's model file of that name that change nothing, by line. They are not refused: a key may
// stand there as a note, or for a library that this run did not load. A flag does not count: what it keeps from taking
// effect is not said to be idle for that. A bundled file has none.
func (l *Layered) Idle(file FileID) []model.IdleLine {
	m := l.models[file]
	if m == nil || m.Bundled {
		return nil
	}
	var out []model.IdleLine
	// only a bundled file is loaded by its library, and a user's says with it what `bodies.default` is about
	if m.LibraryLine != 0 && m.Bodies.Default == "" {
		out = append(out, model.IdleLine{Line: m.LibraryLine, Key: "library", Why: "a file of yours needs bodies.default for it to say anything"})
	}
	if m.Bodies.ReasonLine != 0 && !m.Bodies.replaces() {
		out = append(out, model.IdleLine{Line: m.Bodies.ReasonLine, Key: "bodies.reason", Why: "the file replaces no body"})
	}
	for _, t := range m.Bodies.ReadAnyway {
		if !l.keepsSomething(m, t) {
			what := t.Function
			if t.Type != "" {
				what = "a method of " + t.Type
			}
			out = append(out, model.IdleLine{Line: t.Line, Key: "bodies.read_anyway",
				Why: "no row in use moves or checks a value of " + what + ", and it takes back no replaced type"})
		}
	}
	slices.SortStableFunc(out, func(a, b model.IdleLine) int { return cmp.Compare(a.Line, b.Line) })
	return out
}

// keepsSomething says whether an item of the file's `read_anyway` changes what a run does: it takes back a type that a
// bundled file replaces (a user's file that replaces the same type is a conflict, refused at Load), or it is about a
// row, of any file, that moves or checks a value (flowsUnlessBody).
func (l *Layered) keepsSomething(m *Model, t Target) bool {
	for _, o := range l.models {
		if o.Bundled && o.Language == m.Language && t.Type != "" &&
			slices.ContainsFunc(o.Bodies.ReplacedByRows, func(r Target) bool { return r.Type == t.Type }) {
			return true
		}
	}
	return slices.ContainsFunc(l.Rows, func(row *Row) bool {
		if row.Language != m.Language || row.Kind != RowFunction ||
			row.Name != t.Function && (t.Type == "" || !typeCovers(t.Type, row.Name)) {
			return false
		}
		if _, read := l.readSetting(m.Language, row.Name, false); !read {
			return false
		}
		// the lowering says what a row makes; its errors are those of RuleSet
		lw := &lowering{l: l, m: m}
		lw.row(share{Row: *row, named: true})
		return len(lw.rs.Propagators)+len(lw.rs.Sanitizers) > 0
	})
}
