package model

import (
	"fmt"
	"regexp"
	"slices"
)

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
