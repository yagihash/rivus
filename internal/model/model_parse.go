package model

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v4"
)

// Parse reads one rule file that comes from outside: a file of -rules, or one that a project brings. origin is its path, and
// says nothing about what the file may hold.
func Parse(r io.Reader, origin string) (*RuleSet, error) {
	return parse(r, origin, false)
}

// ParseBuiltin reads one of the rule files that rivus embeds; its origin is "builtin:" and the name. Only these may say
// `origin: builtin` and have the rows that are for the built-in sets.
func ParseBuiltin(r io.Reader, name string) (*RuleSet, error) {
	return parse(r, "builtin:"+name, true)
}

func parse(r io.Reader, origin string, builtin bool) (*RuleSet, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var rs RuleSet
	if err := dec.Decode(&rs); err != nil {
		return nil, fmt.Errorf("%s: %w", origin, err)
	}
	// A rule file is one document: what follows a `---` would be neither read nor checked, and a sink or a
	// sanitizer written there would be silently void. An empty one (a trailing `---`) is fine.
	for {
		var next yaml.Node
		err := dec.Decode(&next)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: after the first YAML document: %w", origin, err)
		}
		if next.Kind != 0 && !(next.Kind == yaml.DocumentNode && len(next.Content) == 1 && next.Content[0].Kind == yaml.ScalarNode && next.Content[0].Tag == "!!null") {
			return nil, fmt.Errorf("%s: line %d: a rule file is one YAML document: what follows the second \"---\" is not read (put the rules in one document, or in another file)", origin, next.Line)
		}
	}
	rs.Origin, rs.builtin = origin, builtin
	setAdoptLines(data, rs.AdoptRules)
	// `builtin` says that rivus itself embeds the rule: a file that comes from outside cannot say it (it would
	// make its own rules look vetted, and the filters of origin would take it for one of rivus')
	if !builtin {
		if err := rs.rejectBuiltinOrigin(); err != nil {
			return nil, fmt.Errorf("%s: %w", origin, err)
		}
	}
	rs.fillOrigins()
	if err := rs.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", origin, err)
	}
	if !builtin {
		if err := rs.rejectBuiltinOnlyRuns(); err != nil {
			return nil, fmt.Errorf("%s: %w", origin, err)
		}
	}
	return &rs, nil
}

// rejectBuiltinOrigin is an error for a rule set that claims the origin builtin (itself, or in one of its rules).
func (rs *RuleSet) rejectBuiltinOrigin() error {
	const msg = "origin: builtin is for the rules that rivus embeds; a rule file says human or llm (or says nothing: human)"
	if rs.DefaultOrigin == OriginBuiltin {
		return fmt.Errorf("origin: %s", msg)
	}
	check := func(what string, i int, p Provenance) error {
		if p.Origin == OriginBuiltin {
			return fmt.Errorf("%s[%d].origin: %s", what, i, msg)
		}
		return nil
	}
	for i, s := range rs.Sources {
		if err := check("sources", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Sinks {
		if err := check("sinks", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Sanitizers {
		if err := check("sanitizers", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Propagators {
		if err := check("propagators", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Globals {
		if err := check("globals", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.ConfigReads {
		if err := check("config_reads", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Runs {
		if err := check("runs", i, s.Provenance); err != nil {
			return err
		}
	}
	for i, s := range rs.Roles {
		if err := check("roles", i, s.Provenance); err != nil {
			return err
		}
	}
	return nil
}

// RedactValues is the error without the text of the values in it: the YAML decoder quotes the value it could not
// read (`cannot unmarshal !!str `...` into ...`), and a rule file that is a link to another file would show the
// start of that file.
func RedactValues(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", backquoted.ReplaceAllString(err.Error(), "`…`"))
}

var backquoted = regexp.MustCompile("`[^`]*`")

// fillOrigins gives every rule an origin: its own, else the rule set's, else
// builtin for the embedded rule sets and human for the others.
func (rs *RuleSet) fillOrigins() {
	def := rs.DefaultOrigin
	if def == "" {
		def = OriginHuman
		if rs.builtin {
			def = OriginBuiltin
		}
		rs.DefaultOrigin = def
	}
	fill := func(p *Provenance) {
		if p.Origin == "" {
			p.Origin = def
		}
	}
	for i := range rs.Sources {
		fill(&rs.Sources[i].Provenance)
	}
	for i := range rs.Sinks {
		fill(&rs.Sinks[i].Provenance)
	}
	for i := range rs.Sanitizers {
		fill(&rs.Sanitizers[i].Provenance)
	}
	for i := range rs.Propagators {
		fill(&rs.Propagators[i].Provenance)
	}
	for i := range rs.Globals {
		fill(&rs.Globals[i].Provenance)
	}
	for i := range rs.ConfigReads {
		fill(&rs.ConfigReads[i].Provenance)
	}
	for i := range rs.Runs {
		fill(&rs.Runs[i].Provenance)
	}
	for i := range rs.Roles {
		fill(&rs.Roles[i].Provenance)
	}
}

// WithoutSourcesSinks returns a copy of a rule set without the sources and the sinks that are rivus's own: the ones that
// a user's file adds to a row or a rule of the set stay, a sink also where only its use is the user's.
func (rs *RuleSet) WithoutSourcesSinks() *RuleSet {
	out := *rs
	out.Sources = slices.DeleteFunc(slices.Clone(rs.Sources), func(s Source) bool { return s.Origin == OriginBuiltin })
	out.Sinks = slices.DeleteFunc(slices.Clone(rs.Sinks), func(s Sink) bool { return s.Origin == OriginBuiltin && !s.UsersUse })
	out.SourcesSinksLeftOut = true
	return &out
}

// WithoutOrigin returns a copy of the rule set without the rules of the
// given origin, and the number of rules left out.
func (rs *RuleSet) WithoutOrigin(origin string) (*RuleSet, int) {
	out := *rs
	out.Sources, out.Sinks, out.Sanitizers, out.Propagators, out.Globals, out.ConfigReads, out.Runs, out.Roles = nil, nil, nil, nil, nil, nil, nil, nil
	n := 0
	for _, r := range rs.Sources {
		if r.Origin == origin {
			n++
		} else {
			out.Sources = append(out.Sources, r)
		}
	}
	for _, r := range rs.Sinks {
		if r.Origin == origin {
			n++
		} else {
			out.Sinks = append(out.Sinks, r)
		}
	}
	for _, r := range rs.Sanitizers {
		if r.Origin == origin {
			n++
		} else {
			out.Sanitizers = append(out.Sanitizers, r)
		}
	}
	for _, r := range rs.Propagators {
		if r.Origin == origin {
			n++
		} else {
			out.Propagators = append(out.Propagators, r)
		}
	}
	for _, r := range rs.Globals {
		if r.Origin == origin {
			n++
		} else {
			out.Globals = append(out.Globals, r)
		}
	}
	for _, r := range rs.ConfigReads {
		if r.Origin == origin {
			n++
		} else {
			out.ConfigReads = append(out.ConfigReads, r)
		}
	}
	for _, r := range rs.Runs {
		if r.Origin == origin {
			n++
		} else {
			out.Runs = append(out.Runs, r)
		}
	}
	for _, r := range rs.Roles {
		if r.Origin == origin {
			n++
		} else {
			out.Roles = append(out.Roles, r)
		}
	}
	return &out, n
}
