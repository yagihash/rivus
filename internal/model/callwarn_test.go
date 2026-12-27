package model

import (
	"strings"
	"testing"
)

func TestCallWarnings(t *testing.T) {
	row := func(sym, fn string, params *int, with ...string) Propagator {
		return Propagator{Symbol: sym, Calls: []CallRow{{Fn: fn, Params: params, With: with}}}
	}
	one, two := 1, 2
	rs := Merge(built(t, "test", RuleSet{Name: "t", Propagators: []Propagator{
		row("sort.Slice", "arg1", &two, "arg0"),
		row("strings.Map", "arg0", nil, "arg1"),
		row("strings.Map", "arg0", &one, "arg1", "arg1"),
		row("a.Handle", "arg0", &two, "recv"),
		row("a.Handle2", "arg0", &two, "", "recv"),
		row("a.Handle3", "arg0", &two, "", "recv", "arg1"),
		row("a.Unknown", "arg0", nil, "recv"),
	}}))
	got := rs.CallWarnings()
	if len(got) != 4 {
		t.Fatalf("warnings = %q, want 4 (sort.Slice, the second strings.Map, a.Handle, a.Handle3)", got)
	}
	for i, sym := range []string{"sort.Slice", "strings.Map", "a.Handle", "a.Handle3"} {
		if !strings.Contains(got[i], sym+" ") {
			t.Errorf("warning %d = %q, want it to name %s", i, got[i], sym)
		}
	}
}

// A row that says 0 parameters is warned of for any `with`, and a row that says no number is not checked.
func TestCallWarningsOfARowWithNoParameters(t *testing.T) {
	zero := 0
	rs := Merge(built(t, "test", RuleSet{Name: "t", Propagators: []Propagator{
		{Symbol: "a.NotWritten", Calls: []CallRow{{Fn: "arg0", With: WithList{"recv"}}}},
		{Symbol: "a.Zero", Calls: []CallRow{{Fn: "arg0", Params: &zero, With: WithList{"recv"}}}},
		{Symbol: "a.ZeroNoWith", Calls: []CallRow{{Fn: "arg0", Params: &zero}}},
	}}))
	got := rs.CallWarnings()
	if len(got) != 1 || !strings.Contains(got[0], "a.Zero ") || !strings.Contains(got[0], "has 1 entries but the callback has 0 parameters") {
		t.Fatalf("warnings = %q, want one, for a.Zero (1 entry, 0 parameters)", got)
	}
}
