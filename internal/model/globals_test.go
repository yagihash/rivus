package model

import (
	"strings"
	"testing"
)

func parseGlobals(t *testing.T, src string) *RuleSet {
	t.Helper()
	rs, err := Parse(strings.NewReader(src), "test.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// A rule says that a package variable holds nothing; a rule of another set says everything, and takes it out.
func TestGlobalsHoldNothing(t *testing.T) {
	builtin := parseGlobals(t, "ruleset: a@1\nglobals:\n  - symbol: os.Stderr\n    holds: nothing\n  - symbol: os.Stdout\n    holds: nothing\n")
	r := Merge(builtin)
	if !r.HoldsNothing("os.Stderr") || !r.HoldsNothing("os.Stdout") || r.HoldsNothing("os.Stdin") {
		t.Errorf("holds nothing: %v", r.GlobalsHoldNothing)
	}
	project := parseGlobals(t, "ruleset: b@1\nglobals:\n  - symbol: os.Stderr\n    holds: everything\n")
	for _, order := range [][]*RuleSet{{builtin, project}, {project, builtin}} {
		m := Merge(order...)
		if m.HoldsNothing("os.Stderr") || !m.HoldsNothing("os.Stdout") {
			t.Errorf("a rule that says everything takes the variable out, in any order: %v", m.GlobalsHoldNothing)
		}
	}
}

func TestGlobalsAreChecked(t *testing.T) {
	for name, src := range map[string]string{
		"no symbol":  "ruleset: a@1\nglobals:\n  - holds: nothing\n",
		"no holds":   "ruleset: a@1\nglobals:\n  - symbol: os.Stderr\n",
		"bad holds":  "ruleset: a@1\nglobals:\n  - symbol: os.Stderr\n    holds: metadata\n",
		"builtin":    "ruleset: a@1\nglobals:\n  - symbol: os.Stderr\n    holds: nothing\n    origin: builtin\n",
		"llm no why": "ruleset: a@1\nglobals:\n  - symbol: os.Stderr\n    holds: nothing\n    origin: llm\n",
	} {
		if _, err := Parse(strings.NewReader(src), "test.yaml"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// config_reads takes origin and rationale like the other sections: the origin is filled in, checked, and left out by WithoutOrigin.
func TestConfigReadsHaveProvenance(t *testing.T) {
	rs := parseGlobals(t, "ruleset: a@1\nconfig_reads:\n"+
		"  - symbol: os.Getenv\n"+
		"  - symbol: os.Open\n    origin: llm\n    rationale: reads a file\n    decided_at: 2026-12-19\n    model_version: m1\n"+
		"  - symbol: os.ReadFile\n    origin: human\n    rationale: reads a file\n")
	if got := []string{rs.ConfigReads[0].Origin, rs.ConfigReads[1].Origin, rs.ConfigReads[2].Origin}; got[0] != OriginHuman || got[1] != OriginLLM || got[2] != OriginHuman {
		t.Errorf("origins = %v", got)
	}
	if rs.ConfigReads[2].Rationale != "reads a file" {
		t.Errorf("rationale = %q", rs.ConfigReads[2].Rationale)
	}
	out, n := rs.WithoutOrigin(OriginLLM)
	if n != 1 || len(out.ConfigReads) != 2 || out.ConfigReads[0].Symbol != "os.Getenv" || out.ConfigReads[1].Symbol != "os.ReadFile" {
		t.Errorf("without llm: n=%d %+v", n, out.ConfigReads)
	}
	if len(rs.ConfigReads) != 3 {
		t.Error("WithoutOrigin changed the rule set")
	}
	for name, src := range map[string]string{
		"builtin":    "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: builtin\n",
		"llm no why": "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: llm\n",
		"bad origin": "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: x\n",
	} {
		if _, err := Parse(strings.NewReader(src), "test.yaml"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	// The built-in rules say builtin without writing it.
	b, err := Parse(strings.NewReader("ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n"), "builtin:x")
	if err != nil || b.ConfigReads[0].Origin != OriginBuiltin {
		t.Errorf("builtin: %v %+v", err, b)
	}
}
