package modelfile

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A condition on a type can be about one variadic argument: argument_type_is takes `of: varargN`.
func TestConditionOnTheTypeOfAVariadicArgument(t *testing.T) {
	typed := func(of string) string {
		return "only_when: [{fact: argument_type_is, of: " + of + ", types: [string]}]"
	}
	got, err := lower(t, conditioned(typed("vararg2")), "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if c := got.Sinks[0].WhenArgType; c == nil || c.Of != model.CondVararg || c.Arg != 2 {
		t.Fatalf("condition = %+v, want the variadic argument 2", c)
	}
	for _, of := range []string{"varargs", "vararg0.X", "vararg01"} {
		if _, _, err := layer(t, conditioned(typed(of)), Options{}); err == nil || !strings.Contains(err.Error(), "m.yaml:") {
			t.Errorf("of: %s: got %v, want an error with a line", of, err)
		}
	}
	for _, other := range []string{
		"not_when: [{fact: argument_constant_is, of: vararg0, values: [x]}]",
		"not_when: [{fact: argument_map_entry_is, of: vararg0, key: k, values: [v]}]",
		"not_when: [{fact: earlier_header_is, on: vararg0, via: a.V, set: a.S, key: k, values: [v]}]",
	} {
		if _, _, err := layer(t, conditioned(other), Options{}); err == nil {
			t.Errorf("%s: a condition other than the type took a variadic argument", other)
		}
	}
}

// Dart and Rust have no variadic functions: the condition is refused at its line. A condition on argN is taken there.
func TestConditionOnAVariadicArgumentOnlyInGo(t *testing.T) {
	for _, language := range []string{"dart", "rust"} {
		for of, refused := range map[string]bool{"vararg0": true, "arg0": false} {
			text := "model: test/m\nlanguage: " + language + "\nentries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: " + of + ", types: [String]}]}]\n"
			_, err := Load([]File{{Name: "m.yaml", Data: []byte(text)}})
			said := err != nil && strings.Contains(err.Error(), "m.yaml:5") && strings.Contains(err.Error(), "only Go has variadic arguments")
			if said != refused || !refused && err != nil {
				t.Errorf("%s of: %s: got %v, want refused = %t", language, of, err, refused)
			}
		}
	}
}
