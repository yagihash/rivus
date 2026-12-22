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
	parse := func(keys string) (*Sink, error) {
		rs, err := Parse(strings.NewReader("sinks:\n  - symbol: a.F\n    category: sql\n    "+keys+"\n"), "t")
		if err != nil {
			return nil, err
		}
		return &rs.Sinks[0], nil
	}
	for keys, want := range map[string][]int{
		"varargs: all":                {2},
		"varargs: [0, 2]":             nil,
		"args: [0]\n    varargs: [1]": {0},
	} {
		s, err := parse(keys)
		if err != nil {
			t.Errorf("%q: %v", keys, err)
			continue
		}
		if got := s.WholeArgs(3); !slices.Equal(got, want) {
			t.Errorf("%q: whole arguments %v, want %v", keys, got, want)
		}
	}
	for _, bad := range []string{"varargs: some", "varargs: []", "varargs: [-1]", "varargs: 0", "varargs: all\n    field: Q"} {
		if _, err := parse(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
