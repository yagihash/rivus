package model

import (
	"strings"
	"testing"
)

// A rule says that a package variable holds nothing; a rule of another set says everything, and takes it out.
func TestGlobalsHoldNothing(t *testing.T) {
	builtin := built(t, "test.yaml", RuleSet{Name: "a@1", Globals: []GlobalRule{{Symbol: "os.Stderr", Holds: "nothing"}, {Symbol: "os.Stdout", Holds: "nothing"}}})
	r := Merge(builtin)
	if !r.HoldsNothing("os.Stderr") || !r.HoldsNothing("os.Stdout") || r.HoldsNothing("os.Stdin") {
		t.Errorf("holds nothing: %v", r.GlobalsHoldNothing)
	}
	project := built(t, "test.yaml", RuleSet{Name: "b@1", Globals: []GlobalRule{{Symbol: "os.Stderr", Holds: "everything"}}})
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
	rs := built(t, "test.yaml", RuleSet{Name: "a@1", ConfigReads: []ConfigRead{
		{Symbol: "os.Getenv"},
		{Symbol: "os.Open", Provenance: Provenance{Origin: OriginLLM, Rationale: "reads a file", DecidedAt: "2026-12-19", ModelVersion: "m1"}},
		{Symbol: "os.ReadFile", Provenance: Provenance{Origin: OriginHuman, Rationale: "reads a file"}},
	}})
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
	// The built-in rules say builtin without writing it.
	b, err := Build(RuleSet{Name: "a@1", ConfigReads: []ConfigRead{{Symbol: "os.Getenv"}}}, "builtin:x", true)
	if err != nil || b.ConfigReads[0].Origin != OriginBuiltin {
		t.Errorf("builtin: %v %+v", err, b)
	}
}

func TestConfigReadsRefuseAWrongProvenance(t *testing.T) {
	for name, src := range map[string]string{
		"builtin":    "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: builtin\n",
		"llm no why": "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: llm\n",
		"bad origin": "ruleset: a@1\nconfig_reads:\n  - symbol: os.Getenv\n    origin: x\n",
	} {
		if _, err := Parse(strings.NewReader(src), "test.yaml"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
