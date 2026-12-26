package main

import (
	"maps"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// rowsOf is which rows a rule set has: the kind of rule, its function or type, and the category of a sink.
func rowsOf(rs *model.RuleSet) []string {
	out := map[string]bool{}
	for _, s := range rs.Sources {
		out["source "+s.Symbol+s.Type+s.Extends+s.Field+s.Marker] = true
	}
	for _, s := range rs.Sinks {
		out["sink "+s.Symbol+" "+s.Category] = true
	}
	for _, s := range rs.Sanitizers {
		out["sanitizer "+s.Symbol] = true
	}
	for _, p := range rs.Propagators {
		out["propagator "+p.Symbol] = true
	}
	for _, g := range rs.Globals {
		out["global "+g.Symbol] = true
	}
	for _, c := range rs.ConfigReads {
		out["config read "+c.Symbol] = true
	}
	for _, c := range rs.Runs {
		out["runs "+c.Symbol] = true
	}
	for _, c := range rs.Roles {
		out["role "+c.Symbol] = true
	}
	return slices.Sorted(maps.Keys(out))
}

// A flag leaves out, and a replacement pack is told by, the rows of a file, so what is read from a model file has the rows of
// the rule set it was converted from and no others, also for a function that several files have.
func TestConvertedRowsStayInTheirFile(t *testing.T) {
	_, all, got := readBack(t)
	compared := 0
	for i, c := range all {
		want, have := rowsOf(c.done), rowsOf(got[i])
		compared += len(want)
		for _, r := range without(want, have) {
			t.Errorf("%s: not read: %s", c.name, r)
		}
		for _, r := range without(have, want) {
			t.Errorf("%s: read and not its own: %s", c.name, r)
		}
	}
	if compared == 0 {
		t.Error("no row was compared")
	}
}
