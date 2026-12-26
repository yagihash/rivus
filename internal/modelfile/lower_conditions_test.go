package modelfile

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const (
	headerFact = `{fact: earlier_header_is, on: %on, via: a.W.Header, set: a.H.Set, seal: a.W.Seal, key: Content-Type, values: [text/plain, "*+json"], ignore_case: true, media_type: true}`
	headerCond = `{%obj, via: a.W.Header, set: a.H.Set, seal: a.W.Seal, key: Content-Type, values: [text/plain, "*+json"], ignore_case: true, media_type: true}`
)

// conditioned is a use at arg1 with the conditions, of the one rule.
func conditioned(keys string) codeCase {
	return ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1, "+keys+"}]\n")
}

// A use with conditions makes the sink that the current form makes of the four conditions.
func TestRuleSetOfConditions(t *testing.T) {
	header := func(on, obj string) (string, string) {
		return strings.Replace(headerFact, "%on", on, 1), "unless_header_set: " + strings.Replace(headerCond, "%obj", obj, 1)
	}
	argHeader, argHeaderWant := header("arg0", "arg: 0")
	recvHeader, recvHeaderWant := header("recv", "recv: true")
	const (
		typeFact  = `{fact: argument_type_is, of: arg0, types: [a.W]}`
		valueFact = `{fact: argument_constant_is, of: arg0, values: [text/plain], media_type: true}`
		valueWant = `unless_arg_value: {arg: 0, values: [text/plain], media_type: true}`
		entryFact = `{fact: argument_map_entry_is, of: arg2, key: Content-Type, values: [text/plain], ignore_case: true, media_type: true}`
		entryWant = `unless_arg_entry: {arg: 2, key: Content-Type, values: [text/plain], ignore_case: true, media_type: true}`
	)
	for _, c := range []struct {
		name, keys, want string
	}{
		{"type", "only_when: [" + typeFact + "]", "when_arg_type: {arg: 0, types: [a.W]}"},
		{"type of the receiver", "only_when: [{fact: argument_type_is, of: recv, types: [a.W]}]", "when_arg_type: {recv: true, types: [a.W]}"},
		{"constant", "not_when: [" + valueFact + "]", valueWant},
		{"map entry", "not_when: [" + entryFact + "]", entryWant},
		{"map entry of a named argument", "not_when: [{fact: argument_map_entry_is, of: named.headers, key: k, values: [v]}]", "unless_arg_entry: {named: headers, key: k, values: [v]}"},
		{"header on an argument", "not_when: [" + argHeader + "]", argHeaderWant},
		{"header on the receiver", "not_when: [" + recvHeader + "]", recvHeaderWant},
		{"all four", "only_when: [" + typeFact + "], not_when: [" + argHeader + ", " + valueFact + ", " + entryFact + "]",
			"when_arg_type: {arg: 0, types: [a.W]}\n    " + argHeaderWant + "\n    " + valueWant + "\n    " + entryWant},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := lower(t, conditioned(c.keys), "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			want, err := model.Parse(strings.NewReader("sinks:\n  - symbol: a.F\n    args: [1]\n    category: sql\n    "+c.want+"\n"), "want.yaml")
			if err != nil {
				t.Fatal(err)
			}
			for _, sinks := range [][]model.Sink{got.Sinks, want.Sinks} {
				for i := range sinks {
					sinks[i].Provenance = model.Provenance{}
					sinks[i].UsersUse = false
				}
			}
			if !reflect.DeepEqual(got.Sinks, want.Sinks) {
				t.Errorf("got\n%s\nwant\n%s", canonical(got.Sinks), canonical(want.Sinks))
			}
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
		{"a constant in only_when", conditioned("only_when: [" + value + "]"), "only_when: argument_constant_is can only be in not_when"},
		{"a type in not_when", conditioned("not_when: [" + typ + "]"), "not_when: argument_type_is can only be in only_when"},
		{"two types", conditioned("only_when: [" + typ + ", " + typ + "]"), "written twice"},
		{"two constants", conditioned("not_when: [" + value + ", " + value + "]"), "written twice"},
		{"a type of a named argument", conditioned("only_when: [{fact: argument_type_is, of: named.a, types: [a.W]}]"), "named argument"},
		{"a constant of the receiver", conditioned("not_when: [{fact: argument_constant_is, of: recv, values: [x]}]"), "argN"},
		{"a map of the receiver", conditioned("not_when: [{fact: argument_map_entry_is, of: recv, key: k, values: [v]}]"), "receiver"},
		{"a header on a named argument", conditioned("not_when: [{fact: earlier_header_is, on: named.a, via: a.V, set: a.S, key: k, values: [v]}]"), "named argument"},
		{"a prefix", conditioned(`not_when: [{fact: argument_constant_is, of: arg0, values: ["application/json*"]}]`), "cannot end in `*`"},
		{"conditions at one of two places", ruled(oneRule(everySource, sqlUse, ""), two), "different conditions"},
		{"a rule that matches the label and names the function", named("{label: sql.statement}, {function: a.F, at: arg1}", "arg1"), atNamed},
		{"a rule that only names the function", named("{function: a.F, at: arg1}", "arg1"), atNamed},
		{"a second rule that names the function", codeCase{"bundled-rules.yaml",
			oneRule(everySource, sqlUse, "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{function: a.F, at: arg1}]}]\n"),
			"m.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg1, only_when: [" + typ + "]}]\n"}, atNamed},
		{"a rule that names every argument", named("{function: a.F, at: args}", "arg1"), atNamed},
		{"a rule that names one of the arguments of the use", named("{function: a.F, at: arg1}", "args"), atNamed},
		{"a rule that names every argument, and a use at a named one", named("{function: a.F, at: args}", "named.q"), atNamed},
		{"a condition and a rule that names another place", named("{label: sql.statement}, {function: a.F, at: arg1}", "arg0"), "different conditions"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, c.files, "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), c.say) || !strings.Contains(err.Error(), ".yaml:") {
				t.Errorf("got %v, want an error about %q with a line of a file", err, c.say)
			}
		})
	}
}
