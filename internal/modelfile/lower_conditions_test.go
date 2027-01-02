package modelfile

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const (
	headerFact = `{fact: earlier_header_is, on: %on, via: a.W.Header, set: a.H.Set, seal: a.W.Seal, key: Content-Type, values: [text/plain, "*+json"], ignore_case: true, media_type: true}`
)

// conditioned is a use at arg1 with the conditions, of the one rule.
func conditioned(keys string) codeCase {
	return ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1, "+keys+"}]\n")
}

// A use with conditions makes a sink with the four conditions.
func TestRuleSetOfConditions(t *testing.T) {
	header := func(on string) string { return strings.Replace(headerFact, "%on", on, 1) }
	argHeader, recvHeader := header("arg0"), header("recv")
	const (
		typeFact  = `{fact: argument_type_is, of: arg0, types: [a.W]}`
		valueFact = `{fact: argument_constant_is, of: arg0, values: [text/plain], media_type: true}`
		entryFact = `{fact: argument_map_entry_is, of: arg2, key: Content-Type, values: [text/plain], ignore_case: true, media_type: true}`
	)
	for _, c := range []struct {
		name, keys string
	}{
		{"type", "only_when: [" + typeFact + "]"},
		{"type of the receiver", "only_when: [{fact: argument_type_is, of: recv, types: [a.W]}]"},
		{"constant", "not_when: [" + valueFact + "]"},
		{"map entry", "not_when: [" + entryFact + "]"},
		{"map entry of a named argument", "not_when: [{fact: argument_map_entry_is, of: named.headers, key: k, values: [v]}]"},
		{"header on an argument", "not_when: [" + argHeader + "]"},
		{"header on the receiver", "not_when: [" + recvHeader + "]"},
		{"all four", "only_when: [" + typeFact + "], not_when: [" + argHeader + ", " + valueFact + ", " + entryFact + "]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := lower(t, conditioned(c.keys), "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			for i := range got.Sinks {
				got.Sinks[i].Provenance = model.Provenance{}
				got.Sinks[i].UsersUse = false
			}
			sameAsGolden(t, got.Sinks)
		})
	}
}

func TestRuleSetRefusesConditions(t *testing.T) {
	const (
		value = `{fact: argument_constant_is, of: arg0, values: [x]}`
		typ   = `{fact: argument_type_is, of: arg0, types: [a.W]}`
	)
	const atNamed = "a place that a rule names"
	named := func(rule, at string) codeCase {
		return ruled(oneRule(everySource, rule, ""), "used_as: [{label: sql.statement, at: "+at+", only_when: ["+typ+"]}]\n")
	}
	two := "used_as: [{label: sql.statement, at: arg0, only_when: [" + typ + "]}, {label: sql.statement, at: arg1}]\n"
	for _, c := range []struct {
		name  string
		files codeCase
		say   string
	}{
		{"two constants in only_when", conditioned("only_when: [" + value + ", " + value + "]"), "only_when: argument_constant_is is written twice"},
		{"a type in not_when", conditioned("not_when: [" + typ + "]"), "not_when: argument_type_is can only be in only_when"},
		{"two types", conditioned("only_when: [" + typ + ", " + typ + "]"), "written twice"},
		{"two constants", conditioned("not_when: [" + value + ", " + value + "]"), "written twice"},
		{"a type of a named argument", conditioned("only_when: [{fact: argument_type_is, of: named.a, types: [a.W]}]"), "named argument"},
		{"a constant of the receiver", conditioned("not_when: [{fact: argument_constant_is, of: recv, values: [x]}]"), "argN"},
		{"a map of the receiver", conditioned("not_when: [{fact: argument_map_entry_is, of: recv, key: k, values: [v]}]"), "receiver"},
		{"a header on a named argument", conditioned("not_when: [{fact: earlier_header_is, on: named.a, via: a.V, set: a.S, key: k, values: [v]}]"), "named argument"},
		{"conditions at one of two places", ruled(oneRule(everySource, sqlUse, ""), two), "different argument_type_is conditions"},
		{"a rule that matches the label and names the function", named("{label: sql.statement}, {function: a.F, at: arg1}", "arg1"), atNamed},
		{"a rule that only names the function", named("{function: a.F, at: arg1}", "arg1"), atNamed},
		{"a second rule that names the function", codeCase{"bundled-rules.yaml",
			oneRule(everySource, sqlUse, "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{function: a.F, at: arg1}]}]\n"),
			"m.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg1, only_when: [" + typ + "]}]\n"}, atNamed},
		{"a rule that names every argument", named("{function: a.F, at: args}", "arg1"), atNamed},
		{"a rule that names one of the arguments of the use", named("{function: a.F, at: arg1}", "args"), atNamed},
		{"a rule that names every argument, and a use at a named one", named("{function: a.F, at: args}", "named.q"), atNamed},
		{"a condition and a rule that names another place", named("{label: sql.statement}, {function: a.F, at: arg1}", "arg0"), "different argument_type_is conditions"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, c.files, "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), c.say) || !strings.Contains(err.Error(), ".yaml:") {
				t.Errorf("got %v, want an error about %q with a line of a file", err, c.say)
			}
		})
	}
}

// Each fact read from constants is said on either side, and the two sides of one use may say different values.
func TestRuleSetOfConditionsOnBothSides(t *testing.T) {
	side := func(v string) string {
		return "[{fact: argument_constant_is, of: arg0, values: [" + v + "]}, " +
			"{fact: argument_map_entry_is, of: arg2, key: k, values: [" + v + "]}, " +
			"{fact: earlier_header_is, on: recv, via: a.W.Header, set: a.H.Set, key: k, values: [" + v + "]}]"
	}
	got, err := lower(t, conditioned("only_when: "+side("a")+", not_when: "+side("b")), "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		facts model.Facts
		value string
	}{{"only_when", got.Sinks[0].Only, "a"}, {"not_when", got.Sinks[0].Unless, "b"}} {
		f := c.facts
		if f.ArgValue == nil || f.ArgEntry == nil || f.HeaderSet == nil ||
			f.ArgValue.Values[0] != c.value || f.ArgEntry.Values[0] != c.value || f.HeaderSet.Values[0] != c.value {
			t.Errorf("%s: facts = %+v, want the three with the value %q", c.name, f, c.value)
		}
	}
}
