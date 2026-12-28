package modelfile

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// labelRef is a place that names a label: a declaration, or a use in a role.
type labelRef struct {
	file     string
	line     int
	name     string
	role     Role
	bundled  bool
	prefix   bool // a `*` at the end may stand for the rest of a name
	declares bool
}

func (r *reader) ref(n *yaml.Node, name string, role Role, prefix bool) {
	r.refs = append(r.refs, labelRef{file: r.file, line: n.Line, name: name, role: role, bundled: r.bundled, prefix: prefix})
}

// checker makes the checks that need every file. It only asks whether a target is there and whether two things clash:
// it applies nothing. Set.Layer words with it the clashes that show only once flags leave items out.
type checker struct {
	errs Errors
	note string // ends the message of the next errors
}

func (c *checker) errorf(code Code, file string, line int, fix, format string, args ...any) {
	c.errs = append(c.errs, &Error{Code: code, File: file, Line: line, What: fmt.Sprintf(format, args...) + c.note, Fix: fix})
}

func (c *checker) movesConflict(file string, line int) {
	c.errorf(CodeMovesConflict, file, line, "cancel the row and write it whole", "`moves: none` and flows are both said about one function")
}

func (c *checker) valueFromConflict(file string, line int) {
	c.errorf(CodeValueFromConflict, file, line, "cancel the row and write it whole", "`value_from: none` and sources are both said about one place")
}

// sourcesSaid is what the items put together so far say of the sources of one place.
type sourcesSaid struct{ none, some bool }

// add takes what one more item says. It returns the line of what the item says where that contradicts the others, and 0
// where it does not.
func (s *sourcesSaid) add(e Effects) int {
	s.none, s.some = s.none || e.ValueFromNone > 0, s.some || len(e.ValueFrom) > 0
	switch {
	case !s.none || !s.some:
		return 0
	case e.ValueFromNone > 0:
		return e.ValueFromNone
	case len(e.ValueFrom) > 0:
		return e.ValueFrom[0].line
	}
	return 0
}

func (c *checker) duplicateRule(file string, line int, id string) {
	c.errorf(CodeDuplicateRule, file, line, "extend the rule, or cancel it and write it whole", "there is another rule %q", id)
}

func (c *checker) duplicatePair(file string, line int, rule, pair string) {
	c.errorf(CodeDuplicatePair, file, line, "name the pair differently, or add to it with `to_pair`", "rule %q already has a pair %q", rule, pair)
}

func check(set *Set, readers []*reader) Errors {
	c := &checker{}
	var refs []labelRef
	for _, r := range readers {
		refs = append(refs, r.refs...)
	}
	c.labels(refs)
	c.rows(set)
	c.rules(set)
	c.bodies(set)
	return c.errs
}

func (c *checker) labels(refs []labelRef) {
	known := map[string]Role{}
	names := map[Role][]string{}
	for role, ls := range vocabulary {
		for _, l := range ls {
			known[l.Name] = role
			names[role] = append(names[role], l.Name)
		}
	}
	for _, ref := range refs {
		if !ref.declares {
			continue
		}
		if role, ok := known[ref.name]; ok {
			if role != ref.role {
				c.errorf(CodeLabelRoleConflict, ref.file, ref.line, "give each role its own name", "%q is declared for %s and for %s", ref.name, role, ref.role)
			}
			continue
		}
		known[ref.name] = ref.role
		names[ref.role] = append(names[ref.role], ref.name)
	}
	for _, ref := range refs {
		if ref.declares {
			continue
		}
		if ref.bundled && strings.Contains(ref.name, "/") {
			c.errorf(CodeLabelName, ref.file, ref.line, "use a bundled label", "a bundled file names %q: a name with `/` is a user's", ref.name)
			continue
		}
		if stem, ok := strings.CutSuffix(ref.name, "*"); ok && ref.prefix {
			if !slices.ContainsFunc(names[ref.role], func(n string) bool { return strings.HasPrefix(n, stem) }) {
				c.errorf(CodePrefixMatchesNothing, ref.file, ref.line, "write a prefix of a "+ref.role.String()+" label, such as `html.*`", "%q matches no %s label", ref.name, ref.role)
			}
			continue
		}
		role, ok := known[ref.name]
		switch {
		case !ok:
			fix := "declare it under `labels:` of a model file, or use a label that rivus has"
			if near := closest(ref.name, names[ref.role]); near != "" {
				fix = fmt.Sprintf("did you mean %q?", near)
			}
			c.errorf(CodeUnknownLabel, ref.file, ref.line, fix, "there is no label %q", ref.name)
		case role != ref.role:
			c.errorf(CodeLabelWrongRole, ref.file, ref.line, "write a "+ref.role.String()+" label here", "%q is a %s label, used as a %s label", ref.name, role, ref.role)
		}
	}
}

// rowKey is what a row is about.
type rowKey struct{ language, name string }

type rowState struct {
	found, userRow, cancelled bool
	// kind is the first of the kinds that have the name: an `extend` is checked as of it, and `extend` and `cancel` go
	// to the rows that `reaches` says.
	kind        RowKind
	none, flows bool // of moves
}

func (c *checker) rows(set *Set) {
	targets := map[rowKey]*rowState{}
	seen := map[string]bool{} // the rows that must be one of a kind: the user's, or those of one file
	at := func(k rowKey) *rowState {
		if targets[k] == nil {
			targets[k] = &rowState{}
		}
		return targets[k]
	}
	moves := func(s *rowState, m Moves, file string) {
		s.none, s.flows = s.none || m.None, s.flows || len(m.Flows) > 0
		if s.none && s.flows && (m.None || len(m.Flows) > 0) {
			c.movesConflict(file, m.Line)
		}
	}
	// A bundled row that is cancelled, or replaced by the user's row, is gone before the rows are put together: what it
	// said of moves clashes with nothing.
	gone := map[rowKey]bool{}
	for _, m := range set.Models {
		for _, e := range m.Entries {
			switch e := e.(type) {
			case *CancelRow:
				gone[rowKey{m.Language, e.Target}] = true
			case *FunctionRow:
				if !m.Bundled {
					gone[rowKey{m.Language, e.Function}] = true
				}
			}
		}
	}
	// The sources are of a row, so a kind has its own: a row of the user's replaces the bundled ones of its kind.
	type place struct {
		rowKey
		kind RowKind
	}
	type rowSources struct {
		place
		file    string
		bundled bool
		effects Effects
	}
	var sourceRows []rowSources
	userRows := map[place]bool{}
	sources := map[place]*sourcesSaid{}
	addSources := func(p place, e Effects, file string) {
		if sources[p] == nil {
			sources[p] = &sourcesSaid{}
		}
		if line := sources[p].add(e); line > 0 {
			c.valueFromConflict(file, line)
		}
	}
	for _, m := range set.Models {
		for _, e := range m.Entries {
			var kind, name string
			var rowKind RowKind
			var mv Moves
			var from Effects
			switch e := e.(type) {
			case *FunctionRow:
				kind, rowKind, name, mv = "function", RowFunction, e.Function, e.Moves
				from = e.Effects
			case *TypeRow:
				kind, rowKind, name = "type", RowType, e.Type
				from.ValueFrom = e.ValueFrom
			case *FieldRow:
				kind, rowKind, name = "field", RowField, e.Field
				from.ValueFrom, from.ValueFromNone, from.UsedAs = e.ValueFrom, e.ValueFromNone, e.UsedAs
			case *MarkerRow:
				kind, rowKind, name = "marker", RowMarker, e.Marker
				from.ValueFrom = e.ValueFrom
			default:
				continue
			}
			id := kind + " " + m.Language + " " + name
			if m.Bundled {
				id += " " + m.File
			}
			if seen[id] {
				c.errorf(CodeDuplicateRow, m.File, e.line(), "put what the two say in one row", "there is another row for %q", name)
				continue
			}
			seen[id] = true
			s := at(rowKey{m.Language, name})
			if !s.found || rowKind < s.kind {
				s.kind = rowKind
			}
			s.found = true
			s.userRow = s.userRow || !m.Bundled
			p := place{rowKey{m.Language, name}, rowKind}
			userRows[p] = userRows[p] || !m.Bundled
			sourceRows = append(sourceRows, rowSources{p, m.File, m.Bundled, from})
			if !m.Bundled || !gone[rowKey{m.Language, name}] {
				moves(s, mv, m.File)
			}
		}
	}
	for _, m := range set.Models {
		for _, e := range m.Entries {
			if e, ok := e.(*CancelRow); ok {
				s := targets[rowKey{m.Language, e.Target}]
				if s == nil || !s.found {
					c.errorf(CodeNoCancelTarget, m.File, e.Line, "check the name, or take the cancel out", "no file has a row for %q", e.Target)
					continue
				}
				s.cancelled = true
			}
		}
	}
	for _, x := range sourceRows {
		s := targets[x.rowKey]
		if x.bundled && (userRows[x.place] || s.cancelled && reaches(s.kind, x.kind)) {
			continue
		}
		addSources(x.place, x.effects, x.file)
	}
	for _, m := range set.Models {
		for _, e := range m.Entries {
			if e, ok := e.(*ExtendRow); ok {
				s := targets[rowKey{m.Language, e.Target}]
				switch {
				case s == nil || !s.found:
					c.errorf(CodeNoExtendTarget, m.File, e.Line, "check the name, or write a row with `function:`", "no file has a row for %q", e.Target)
				case s.cancelled && !s.userRow:
					c.errorf(CodeExtendCancelled, m.File, e.Line, "write your own row, or take the cancel or the extend out", "%q is cancelled and extended", e.Target)
				default:
					c.extendsSources(m.File, e, s.kind)
					moves(s, e.Add.Moves, m.File)
					// a type and a marker refuse `none` itself (extendsSources)
					if s.kind == RowFunction || s.kind == RowField {
						addSources(place{rowKey{m.Language, e.Target}, s.kind}, e.Add, m.File)
					}
				}
			}
		}
	}
}

// extendsSources checks what `add` says against the kind of its target.
func (c *checker) extendsSources(file string, e *ExtendRow, kind RowKind) {
	takesAt := kind == RowFunction || kind == RowType
	what := "field"
	if kind == RowMarker {
		what = "marker"
	}
	if !takesAt {
		rest := e.Add
		rest.ValueFrom, rest.ValueFromNone = nil, 0
		if canonical(rest) != canonical(Effects{}) {
			c.errorf(CodeUnknownField, file, e.Line, "keep only value_from in `add`", "%q is a %s: only value_from can be added to it", e.Target, what)
		}
	}
	unknown := func(u SourceUse, key string) {
		c.errorf(CodeUnknownField, file, u.line, "take `"+key+"` out", "%q: an item of value_from has no key %q", e.Target, key)
	}
	if e.Add.ValueFromNone > 0 && (kind == RowType || kind == RowMarker) {
		c.errorf(CodeValue, file, e.Add.ValueFromNone, "write `cancel: "+e.Target+"` to take the row out", "`value_from: none` cannot be added to %q", e.Target)
	}
	for _, u := range e.Add.ValueFrom {
		if takesAt && u.At == nil {
			c.errorf(CodeMissingField, file, u.line, "add `at:`", "an item of value_from has no %q", "at")
		}
		if !takesAt && u.At != nil {
			unknown(u, "at")
		}
		if kind == RowFunction {
			if u.As != "" && u.As != "parameter" {
				c.errorf(CodeValue, file, u.line, "write `as: parameter`, or take `as` out", "%q is a function: `as` is parameter", e.Target)
			} else if code, fix, what := parameterKeys(u); code != "" {
				c.errorf(code, file, u.line, fix, "%q: %s", e.Target, what)
			}
		}
		if kind != RowMarker {
			if u.As != "" && kind != RowFunction {
				unknown(u, "as")
			}
			if u.MarkerCall != "" {
				unknown(u, "marker_call")
			}
			continue
		}
		switch u.As {
		case "parameter":
		case "":
			c.errorf(CodeMissingField, file, u.line, "add `as: parameter`", "an item of value_from has no %q", "as")
		default:
			c.errorf(CodeValue, file, u.line, "write `as: parameter`", "%q is a marker: `as` is parameter", e.Target)
		}
	}
}

func (c *checker) rules(set *Set) {
	cancelled := map[string]bool{}
	for _, f := range set.Rules {
		for _, e := range f.Rules {
			if e, ok := e.(*CancelRule); ok {
				cancelled[e.Target] = true
			}
		}
	}
	// the rule that each id stands for: the user's where the bundled one is cancelled
	rules := map[string]*Rule{}
	user := map[string]bool{}
	for _, side := range []bool{true, false} { // the bundled files first
		for _, f := range set.Rules {
			if f.Bundled != side {
				continue
			}
			for _, e := range f.Rules {
				r, ok := e.(*Rule)
				if !ok {
					continue
				}
				if _, ok := rules[r.ID]; ok && (user[r.ID] || side || !cancelled[r.ID]) {
					c.duplicateRule(f.File, r.Line, r.ID)
					continue
				}
				rules[r.ID], user[r.ID] = r, !side
			}
		}
	}
	pairs := map[string]map[string]bool{}
	addPairs := func(id, file string, ps []Pair) {
		for _, p := range ps {
			if pairs[id][p.Name] {
				c.duplicatePair(file, p.Line, id, p.Name)
				continue
			}
			pairs[id][p.Name] = true
		}
	}
	for _, f := range set.Rules {
		for _, e := range f.Rules {
			if r, ok := e.(*Rule); ok && rules[r.ID] == r {
				pairs[r.ID] = map[string]bool{}
				addPairs(r.ID, f.File, r.Pairs)
			}
		}
	}
	type extension struct {
		file string
		x    *ExtendRule
	}
	var extensions []extension
	for _, f := range set.Rules {
		for _, e := range f.Rules {
			switch e := e.(type) {
			case *CancelRule:
				if rules[e.Target] == nil {
					c.errorf(CodeNoCancelTarget, f.File, e.Line, "check the id, or take the cancel out", "there is no rule %q", e.Target)
				}
			case *ExtendRule:
				switch {
				case rules[e.Target] == nil:
					c.errorf(CodeNoExtendTarget, f.File, e.Line, "check the id, or write it with `rule:`", "there is no rule %q", e.Target)
				case cancelled[e.Target] && !user[e.Target]:
					c.errorf(CodeExtendCancelled, f.File, e.Line, "write your own rule, or take the cancel or the extend out", "%q is cancelled and extended", e.Target)
				default:
					extensions = append(extensions, extension{f.File, e})
				}
			}
		}
	}
	for _, e := range extensions {
		for _, p := range e.x.ToPair {
			if !slices.ContainsFunc(rules[e.x.Target].Pairs, func(q Pair) bool { return q.Name == p.Name }) {
				c.errorf(CodeUnknownPair, e.file, p.Line, "name a pair of the rule, or add it under `pairs`", "rule %q has no pair %q", e.x.Target, p.Name)
			}
		}
		addPairs(e.x.Target, e.file, e.x.Pairs)
	}
}

// bodies finds two settings of one target that differ: among all the user's files, and within one bundled file. Two
// bundled files may differ: the body is then read (Layered.layerBodies).
func (c *checker) bodies(set *Set) {
	user := map[string]string{}
	for _, m := range set.Models {
		said := user
		if m.Bundled {
			said = map[string]string{}
		}
		say := func(line int, key, value string) {
			if old, ok := said[key]; ok && old != value {
				c.errorf(CodeBodiesConflict, m.File, line, "keep one setting", "%s is set to %s here and to %s elsewhere", key, value, old)
				return
			}
			said[key] = value
		}
		if m.Bodies.Default != "" {
			for _, module := range m.Modules {
				say(m.Bodies.Line, m.Language+" module "+module, m.Bodies.Default)
			}
		}
		for _, t := range m.Bodies.ReadAnyway {
			say(t.Line, m.Language+" "+t.Function+t.Type, BodiesRead)
		}
		for _, t := range m.Bodies.ReplacedByRows {
			say(t.Line, m.Language+" "+t.Function+t.Type, BodiesReplaced)
		}
	}
}
