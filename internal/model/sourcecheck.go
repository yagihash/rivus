package model

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// SharedCheck is the check that a value with the label has from the start at a place that the rules of srcs make a
// source: the one that every rule among them that gives the label says. A rule that gives the label with no check, or
// with another one, leaves the value unchecked, so that no source is hidden by what another rule says of it.
func SharedCheck(srcs []Source, label string) (Sanitizer, bool) {
	var shared Sanitizer
	found := false
	for _, s := range srcs {
		if !slices.Contains(s.Labels, label) {
			continue
		}
		c, ok := s.Checked[label]
		if !ok || found && !SameCheck(shared, c) {
			return Sanitizer{}, false
		}
		shared, found = c, true
	}
	return shared, found
}

// SameCheck says whether two checks do the same to a value and hide it from the same rules.
func SameCheck(a, b Sanitizer) bool { return checkText(a) == checkText(b) }

func checkText(c Sanitizer) string {
	neutralises := "-"
	if c.Neutralises != nil {
		neutralises = fmt.Sprintf("%q", slices.Sorted(slices.Values(*c.Neutralises)))
	}
	return fmt.Sprintf("%q %q %s", c.Drops, c.Adds, neutralises)
}

// CheckedText is what Checked says, as one string: equal for two rules that check the same labels in the same way.
func (s Source) CheckedText() string {
	var out []string
	for _, label := range slices.Sorted(maps.Keys(s.Checked)) {
		out = append(out, fmt.Sprintf("%q: %s", label, checkText(s.Checked[label])))
	}
	return strings.Join(out, "; ")
}

// addSourceChecks takes the checks of a source into the indexes, as those of the sanitizers: they give labels too.
func (r *Rules) addSourceChecks(s Source) {
	for _, label := range slices.Sorted(maps.Keys(s.Checked)) {
		c := s.Checked[label]
		r.SourceChecks = append(r.SourceChecks, c)
		r.addDerived(c)
	}
}
