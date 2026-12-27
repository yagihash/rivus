package model

import (
	"strings"
	"testing"
)

// replacesSet is a set with a row of each kind; keeps says that a.Kept and the second a.Twice have reads_body.
func replacesSet(replaces, keeps bool) RuleSet {
	flows := []Flow{{From: "arg0", To: "result"}}
	return RuleSet{Name: "t@1", ReplacesBodies: replaces,
		Propagators: []Propagator{
			{Symbol: "a.Flows", Flows: flows},
			{Symbol: "a.Kept", Pure: true, ReadsBody: keeps},
			{Symbol: "a.Twice", Pure: true},
			{Symbol: "a.Twice", Flows: flows, ReadsBody: keeps},
		},
		Sinks: []Sink{{Symbol: "a.Sink", Args: []int{0}, Category: "command"}},
	}
}

func TestReplacesBodiesRefusesWhatWouldNotDoWhatItSays(t *testing.T) {
	t.Parallel()
	builtin := func(src string) error { _, err := ParseBuiltin(strings.NewReader(src), "t"); return err }
	outside := func(src string) error { _, err := Parse(strings.NewReader(src), "t.yaml"); return err }
	for _, c := range []struct {
		name  string
		parse func(string) error
		src   string
		want  string
	}{
		{"built-in rules", builtin, "ruleset: t@1\nreplaces_bodies: true\n", "the rule files of the user only"},
		{"a pack", outside, "ruleset: t@1\nreplaces_bodies: true\npack: {name: x, lang: go, dependencies: [example.com/m]}\n", "the rule files of the user only"},
		{"reads_body in the built-in rules", builtin, "ruleset: t@1\npropagators:\n  - {symbol: a.F, pure: true, reads_body: true}\n", "the rule files of the user only"},
		{"flows_unless_body", outside, "ruleset: t@1\nreplaces_bodies: true\npropagators:\n  - {symbol: a.F, flows_unless_body: true, flows: [{from: arg0, to: result}]}\n", "flows_unless_body"},
	} {
		if err := c.parse(c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

// Only a row that says what a function does stands for a body, and a row of the name with reads_body keeps it.
func TestRowsThatStandForBodies(t *testing.T) {
	t.Parallel()
	r := Merge(built(t, "t.yaml", replacesSet(true, true)))
	for name, want := range map[string]int{"a.Flows": 1, "a.Kept": 0, "a.Twice": 0, "a.Sink": 0, "a.Other": 0} {
		if got := len(r.Replacing(name)); got != want {
			t.Errorf("Replacing(%s): %d rows, want %d", name, got, want)
		}
	}
	if got := len(r.ReplacingRows()); got != 2 {
		t.Errorf("ReplacingRows: %d, want a.Flows and the first a.Twice", got)
	}
	r.ReadAllBodies()
	if len(r.ReplacingRows()) != 0 || len(r.Replacing("a.Flows")) != 0 {
		t.Error("ReadAllBodies: rows still stand for bodies")
	}
	if got := Merge(built(t, "t.yaml", replacesSet(false, false))).ReplacingRows(); len(got) != 0 {
		t.Errorf("without replaces_bodies: %d rows", len(got))
	}
}

func TestClosureName(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]string{
		"a.F$1[string]":              "a.F$1",
		"a.F$1":                      "a.F$1",
		"c::m::f::{closure#0}":       "c::m::f::{closure#0}",
		"package:p/f.dart#C.m$1":     "package:p/f.dart#C.m$1",
		"(a.T[int]).M$1":             "(a.T[int]).M$1",
		"example.com/m.Gen[int,int]": "example.com/m.Gen",
	} {
		if got := ClosureName(id); got != want {
			t.Errorf("ClosureName(%s) = %s, want %s", id, got, want)
		}
	}
}
