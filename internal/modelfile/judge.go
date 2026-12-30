package modelfile

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/model"
)

// The values that the reader of the files does not judge at parse time are judged here, as they are turned into rules: a
// file is refused for a value only where the value reaches the rule set. What only the items together show is
// model.Build's to refuse, by name (model.Refusal, model.ItemError), and placed says where the file has the name.

// named is a name of the rule set, as model.Build says it.
type named struct {
	kind model.ItemKind
	name string
}

// has keeps where the file has the name, for placed. The last one said stays: of two items with one name, the second is
// the one that is wrong.
func (lw *lowering) has(kind model.ItemKind, name string, at Ref) {
	if lw.refs == nil {
		lw.refs = map[named]Ref{}
	}
	lw.refs[named{kind, name}] = at
}

// bad refuses a value of the key at the line.
func (lw *lowering) bad(at Ref, fix, format string, args ...any) {
	lw.refuse(Error{CodeValue, at.File.Name, at.Line, fmt.Sprintf(format, args...), fix})
}

// ruleCounts is how many rules of each sort a set has.
type ruleCounts struct{ sources, sinks, sanitizers, propagators int }

func (lw *lowering) count() ruleCounts {
	return ruleCounts{len(lw.rs.Sources), len(lw.rs.Sinks), len(lw.rs.Sanitizers), len(lw.rs.Propagators)}
}

// judgeNames judges the names of the rules made since from, which the item of the key kind with the name, at at, made.
func (lw *lowering) judgeNames(from ruleCounts, kind RowKind, name string, at Ref) {
	major := func(key, s string) {
		if err := model.CheckMajorWildcard(s, key); err != nil {
			lw.bad(at, "write `/v*` only for the major version in a module path", "%s", err)
		}
	}
	for _, s := range lw.rs.Sources[from.sources:] {
		major("function", s.Symbol)
		major("type", s.Type)
		major("field", s.Field)
	}
	for _, s := range lw.rs.Sinks[from.sinks:] {
		major(kindKeys[kind], s.Symbol)
	}
	for _, s := range lw.rs.Sanitizers[from.sanitizers:] {
		major("function", s.Symbol)
	}
	for _, p := range lw.rs.Propagators[from.propagators:] {
		major("function", p.Symbol)
	}
	// only the rows of functions make what Build refuses by the name of a function
	if kind == RowFunction {
		lw.has(model.ItemFunction, name, at)
	}
}

// kindKeys are the keys of an entry that name each kind of row.
var kindKeys = [...]string{RowFunction: "function", RowType: "type", RowField: "field", RowMarker: "marker"}

// judgeRecord judges one record of `checked`: the day and the range are judged where they are read.
func (lw *lowering) judgeRecord(c Checked, v model.VerifiedVersion) {
	at := Ref{lw.m.id(), c.Line}
	lw.has(model.ItemRecord, v.Package, at)
	if err := v.Validate(time.Now()); err != nil {
		lw.bad(at, "write the name of one package", "checked: %s", err)
	}
}

var packName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// judgePack judges the name that a bundled file of a library gives its pack, and its libraries.
func (lw *lowering) judgePack(p *model.Pack) {
	m := lw.m
	if !packName.MatchString(p.Name) {
		lw.bad(Ref{m.id(), m.NameLine}, "end `model` with a name of lower case letters, digits, - and _", "model: %q is not a name (lower case letters, digits, - and _)", p.Name)
	}
	at := Ref{m.id(), m.LibraryLine}
	for _, d := range p.Dependencies {
		// a Go module whose path has the major in it is written with /v* (model.MajorWildcard), as in `checked`
		if err := model.CheckMajorWildcard(d, "library"); err != nil {
			lw.bad(at, "write `/v*` only for the major version in a module path", "%s", err)
		} else if strings.ContainsAny(strings.ReplaceAll(d, model.MajorWildcard, ""), " \t\r\n*") || strings.Contains(d, "...") {
			lw.bad(at, "write the name of one library", "library: %q is not the name of one library", d)
		}
	}
}

// placed is what model.Build refuses, with the line of the file that has the name it is about.
func (lw *lowering) placed(file FileID, err error) error {
	var n named
	var code Code
	var what, fix string
	var refused *model.Refusal
	var item *model.ItemError
	switch {
	case errors.As(err, &refused):
		n = named{model.ItemFunction, refused.Row}
		code, fix = CodeKeyConflict, "keep the keys that go together"
		list, sep := refused.List, ": "
		if list == "flows" {
			list = flowsKey
		}
		if refused.Key != "" {
			sep = "."
		}
		what = list + sep + refusalSentence(refused)
	case errors.As(err, &item):
		n = named{item.Kind, item.Name}
		code, fix = CodeDuplicateRow, "keep one of the two"
		what = item.Err.Error()
	default:
		return fmt.Errorf("%s: %w", printable(file.Name), err)
	}
	return Errors{{code, file.Name, lw.refs[n].Line, fmt.Sprintf("%s %q: %s", n.kind, n.name, what), fix}}
}
