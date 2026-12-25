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
type checker struct{ errs Errors }

func (c *checker) errorf(code Code, file string, line int, fix, format string, args ...any) {
	c.errs = append(c.errs, &Error{Code: code, File: file, Line: line, What: fmt.Sprintf(format, args...), Fix: fix})
}

func (c *checker) movesConflict(file string, line int) {
	c.errorf(CodeMovesConflict, file, line, "cancel the row and write it whole", "`moves: none` and flows are both said about one function")
}

func (c *checker) duplicateRule(file string, line int, id string) {
	c.errorf(CodeDuplicateRule, file, line, "extend the rule, or cancel it and write it whole", "there is another rule %q", id)
}

func (c *checker) duplicatePair(file string, line int, rule, pair string) {
	c.errorf(CodeDuplicatePair, file, line, "name the pair differently, or add to it with `to_pair`", "rule %q already has a pair %q", rule, pair)
}

func check(set *Set, readers []*reader) Errors {
	c := &checker{}
	bundled := map[string]bool{}
	var refs []labelRef
	for _, r := range readers {
		bundled[r.file] = r.bundled
		refs = append(refs, r.refs...)
	}
	c.labels(refs)
	c.rows(set, bundled)
	c.rules(set, bundled)
	c.bodies(set, bundled)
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
	none, flows               bool // of moves
}

func (c *checker) rows(set *Set, bundled map[string]bool) {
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
				if !bundled[m.File] {
					gone[rowKey{m.Language, e.Function}] = true
				}
			}
		}
	}
	for _, m := range set.Models {
		for _, e := range m.Entries {
			var kind, name string
			var mv Moves
			switch e := e.(type) {
			case *FunctionRow:
				kind, name, mv = "function", e.Function, e.Moves
			case *TypeRow:
				kind, name = "type", e.Type
			default:
				continue
			}
			id := kind + " " + m.Language + " " + name
			if bundled[m.File] {
				id += " " + m.File
			}
			if seen[id] {
				c.errorf(CodeDuplicateRow, m.File, e.line(), "put what the two say in one row", "there is another row for %q", name)
				continue
			}
			seen[id] = true
			s := at(rowKey{m.Language, name})
			s.found = true
			s.userRow = s.userRow || !bundled[m.File]
			if !bundled[m.File] || !gone[rowKey{m.Language, name}] {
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
					moves(s, e.Add.Moves, m.File)
				}
			}
		}
	}
}

func (c *checker) rules(set *Set, bundled map[string]bool) {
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
			if bundled[f.File] != side {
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

// bodies finds two user files that set different things for one target.
func (c *checker) bodies(set *Set, bundled map[string]bool) {
	said := map[string]string{}
	say := func(file string, line int, key, value string) {
		if old, ok := said[key]; ok && old != value {
			c.errorf(CodeBodiesConflict, file, line, "keep one setting", "%s is set to %s here and to %s elsewhere", key, value, old)
			return
		}
		said[key] = value
	}
	for _, m := range set.Models {
		if bundled[m.File] {
			continue
		}
		if m.Module != "" && m.Bodies.Default != "" {
			say(m.File, m.Bodies.Line, m.Language+" module "+m.Module, m.Bodies.Default)
		}
		for _, t := range m.Bodies.ReadAnyway {
			say(m.File, t.Line, m.Language+" "+t.Function+t.Type, "read")
		}
		for _, t := range m.Bodies.ReplacedByRows {
			say(m.File, t.Line, m.Language+" "+t.Function+t.Type, "replaced_by_rows")
		}
	}
}
