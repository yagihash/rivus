package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/packs"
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

// check says an unknown name, with the valid ones: the categories of the sinks of the rules that were loaded and of every pack that rivus ships. It is called after the
// rules are loaded, before the code is read.
func (c *categoryFlags) check(rules *model.Rules) error {
	// with no name to check, the packs need not be built
	if c == nil || (len(c.inc) == 0 && len(c.exc) == 0) {
		return nil
	}
	known := map[string]bool{}
	for _, bySymbol := range []map[string][]model.Sink{rules.Sinks, rules.FieldSinks, rules.ExitSinks} {
		for _, sinks := range bySymbol {
			for _, s := range sinks {
				known[s.Category] = true
			}
		}
	}
	// A pack that is not loaded (its library is not a dependency) has sinks that nothing here reaches, but its categories are
	// still names rivus knows: naming one is not a mistake, it only matches nothing.
	// With -no-builtin-sources-sinks the shipped sinks are not part of the run, so their categories are not known either.
	leftOut := false
	for _, rs := range rules.Sets {
		leftOut = leftOut || rs.SourcesSinksLeftOut
	}
	if !leftOut {
		// The packs are embedded in the binary, so AllSets fails only for a broken build, and the packs' tests catch that. With no
		// error to show, the known categories are then only the loaded rules'.
		all, _ := packs.AllSets()
		for _, rs := range all {
			for _, s := range rs.Sinks {
				known[s.Category] = true
			}
		}
	}
	valid := make([]string, 0, len(known))
	for k := range known {
		valid = append(valid, k)
	}
	sort.Strings(valid)
	for _, n := range append(append([]string(nil), c.inc...), c.exc...) {
		if !known[n] {
			return fmt.Errorf("unknown category %q: the known categories (of the rules that were loaded and of the packs rivus ships) are %s", n, strings.Join(valid, ", "))
		}
	}
	return nil
}

// recorded are the flags that narrow the findings, as the graph file records them (none when nothing is narrowed).
func (c *categoryFlags) recorded() map[string]string {
	if c == nil || (len(c.inc) == 0 && len(c.exc) == 0) {
		return nil
	}
	m := map[string]string{}
	if len(c.inc) > 0 {
		m["categories"] = strings.Join(c.inc, ",")
	}
	if len(c.exc) > 0 {
		m["skip-categories"] = strings.Join(c.exc, ",")
	}
	return m
}

// filter is the filter of the report (nil: nothing is left out).
func (c *categoryFlags) filter() *report.CategoryFilter {
	if c == nil {
		return nil
	}
	return &report.CategoryFilter{Include: c.inc, Exclude: c.exc}
}

// noteUnscopedSanitizers says once, for the rule files of the project, that a sanitizer without Neutralises hides the value from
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
		fmt.Fprintf(w, "rivus: %d check(s) of the project's model files (%s ...) add checked.for_every_rule: each hides the value from every rule, not only the ones it is safe for; to hide it from some rules only, add a check of your own (labels.checks) and name it in their not_reported_when_checked\n", n, first)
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
