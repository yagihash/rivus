package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// categoryFlags are -categories and -skip-categories of analyze.
type categoryFlags struct {
	include, skip string
	// the names, once parse has split them
	inc, exc []string
}

// splitCategories splits a list of names separated by commas (spaces around a name are left out).
func splitCategories(flagName, v string) ([]string, error) {
	if v == "" {
		return nil, nil
	}
	var out []string
	for _, n := range strings.Split(v, ",") {
		n = strings.TrimSpace(n)
		if n == "" {
			return nil, fmt.Errorf("-%s: an empty category name in %q", flagName, v)
		}
		out = append(out, n)
	}
	return out, nil
}

// parse reads the flags (what is wrong with their form is said before the analysis is started).
func (c *categoryFlags) parse() error {
	if c.include != "" && c.skip != "" {
		return fmt.Errorf("-categories and -skip-categories cannot be combined: use one of them")
	}
	var err error
	if c.inc, err = splitCategories("categories", c.include); err != nil {
		return err
	}
	if c.exc, err = splitCategories("skip-categories", c.skip); err != nil {
		return err
	}
	return nil
}

// check says an unknown name, with the valid ones: the categories of the sinks of the rules that were loaded. It is called after the
// rules are loaded, before the code is read.
//
// The packs that a run loads are decided after the code is read, so the sinks of every pack that this run could load count as known: a
// category of a pack that the program does not use filters nothing.
func (c *categoryFlags) check(rules *model.Rules, packSets []*model.RuleSet) error {
	if c == nil {
		return nil
	}
	known := map[string]bool{}
	for _, sinks := range rules.Sinks {
		for _, s := range sinks {
			known[s.Category] = true
		}
	}
	for _, rs := range packSets {
		for _, s := range rs.Sinks {
			known[s.Category] = true
		}
	}
	valid := make([]string, 0, len(known))
	for k := range known {
		valid = append(valid, k)
	}
	sort.Strings(valid)
	for _, n := range append(append([]string(nil), c.inc...), c.exc...) {
		if !known[n] {
			return fmt.Errorf("unknown category %q: the rules that were loaded have sinks of %s", n, strings.Join(valid, ", "))
		}
	}
	return nil
}

// filter is the filter of the report (nil: nothing is left out).
func (c *categoryFlags) filter() *report.CategoryFilter {
	if c == nil {
		return nil
	}
	return &report.CategoryFilter{Include: c.inc, Exclude: c.exc}
}

// noteUnscopedSanitizers says once, for the rule files of the project, that a sanitizer without `neutralises` hides the value from
// the sinks of every kind. It is the behaviour of before, kept so that the rules that were written for it go on working.
func noteUnscopedSanitizers(w io.Writer, rules *model.Rules) {
	n := 0
	var first string
	for _, rs := range rules.Sets {
		if !rs.Project {
			continue
		}
		for _, s := range rs.Sanitizers {
			if s.Neutralises == nil {
				if n == 0 {
					first = s.Symbol
				}
				n++
			}
		}
	}
	if n > 0 {
		fmt.Fprintf(w, "rivus: %d sanitizer(s) of the project rules (%s ...) have no `neutralises`: each hides the value from the sinks of every kind, not only the kind it is safe for; write `neutralises: [<categories>]`\n", n, first)
	}
}

// projectCharReadFunctions is how many functions of the project had a value read as one character of a text stop taint.
func projectCharReadFunctions(all []taint.NumericStopCount) int {
	n := 0
	for _, c := range all {
		if c.Char > 0 && !c.Dependency {
			n++
		}
	}
	return n
}
