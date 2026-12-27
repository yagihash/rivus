package model

import (
	"slices"
	"strings"
	"testing"
)

// `varargs` and `varargN` go in `from` and `to` of a plain flow only; a part, a cell and a `calls` row do not take them.
func TestFlowVarargs(t *testing.T) {
	parse := func(row string) error {
		_, err := Parse(strings.NewReader("propagators:\n  - symbol: a.F\n    "+row+"\n"), "t")
		return err
	}
	for _, good := range []string{
		"flows: [{from: arg0, to: varargs}]",
		"flows: [{from: vararg1, to: result}]",
		"flows: [{from: varargs, to: vararg0}]",
	} {
		if err := parse(good); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{
		"flows: [{from: vararg01, to: result}]",
		"flows: [{from: vararg-1, to: result}]",
		`flows: [{from: "varargs[]", to: result}]`,
		"flows: [{from: arg0, to: varargs.value}]",
		"flows: [{from: varargs, to: result, alias: true}]",
		"flows: [{from: varargs, to: result, keep_shape: true}]",
		"flows: [{from: arg0, to: varargs, same_shape: true}]",
		"calls: [{fn: arg0, with: [vararg0]}]",
	} {
		if parse(bad) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}

// A sink names the places of its variadic argument; with them, leaving args out does not take all the arguments.
func TestSinkVarargs(t *testing.T) {
	for _, c := range []struct {
		name string
		sink Sink
		want []int
	}{
		{"all", Sink{Varargs: VarargSet{All: true}}, []int{2}},
		{"places", Sink{Varargs: VarargSet{Index: []int{0, 2}}}, nil},
		{"args beside places", Sink{Args: []int{0}, Varargs: VarargSet{Index: []int{1}}}, []int{0}},
	} {
		c.sink.Symbol, c.sink.Category = "a.F", "sql"
		s := &built(t, "t", RuleSet{Sinks: []Sink{c.sink}}).Sinks[0]
		if got := s.WholeArgs(3); !slices.Equal(got, c.want) {
			t.Errorf("%s: whole arguments %v, want %v", c.name, got, c.want)
		}
	}
}

// A list of places that is empty or wrong, and varargs beside a field, are refused.
func TestSinkVarargsRefused(t *testing.T) {
	parse := func(keys string) error {
		_, err := Parse(strings.NewReader("sinks:\n  - symbol: a.F\n    category: sql\n    "+keys+"\n"), "t")
		return err
	}
	for _, bad := range []string{"varargs: some", "varargs: []", "varargs: [-1]", "varargs: 0", "varargs: all\n    field: Q"} {
		if parse(bad) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
