package modelfile

import (
	"slices"
	"strings"
	"testing"
)

func TestRuleSetOfRowKeys(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	const set = "ruleset: a/b\n"
	for _, c := range []struct {
		name    string
		file    codeCase
		current string
	}{
		{"reorders beside a move",
			userModel(entry + "moves: [{from: arg1, to: arg0}]\n  reorders: true\n"),
			set + "propagators: [{symbol: a.F, flows: [{from: arg1, to: arg0}], reorders: true}]\n"},
		{"reorders beside moves none",
			userModel(entry + "moves: none\n  reorders: true\n"),
			set + "propagators: [{symbol: a.F, pure: true, reorders: true}]\n"},
		{"reorders false",
			userModel(entry + "moves: none\n  reorders: false\n"),
			set + "propagators: [{symbol: a.F, pure: true}]\n"},
		{"shared_fields beside calls alone",
			userModel(entry + "calls: [{function_at: arg0}]\n  shared_fields: [0, 1]\n"),
			set + "propagators: [{symbol: a.F, calls: [{fn: arg0}], shared_fields: [0, 1]}]\n"},
		{"added by extend, each field once",
			codeCase{"bundled.yaml", head + entry + "moves: [{from: arg0, to: result0}]\n  shared_fields: [0, 1]\n",
				"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.F\n  add: {reorders: true, shared_fields: [1, 2]}\n"},
			set + "propagators: [{symbol: a.F, flows: [{from: arg0, to: result0}], reorders: true, shared_fields: [0, 1, 2]}]\n"},
	} {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

// A user's row that shares more fields than the bundled one it replaces drops none of them.
func TestDroppedRowKeys(t *testing.T) {
	const row = "entries:\n- function: a.F\n  moves: none\n  "
	l := layered(t, codeCase{
		"bundled.yaml", head + row + "reorders: true\n  shared_fields: [0, 1]\n",
		"m.yaml", userHead + row + "shared_fields: [0, 1, 2]\n",
	}, Options{})
	if len(l.Overridden) != 1 || !slices.Equal(l.Overridden[0].Dropped, []string{"reorders true"}) {
		t.Errorf("overridden = %+v", l.Overridden)
	}
}

// What an extend repeats of the keys is redundant field by field, in any order.
func TestRedundantRowKeys(t *testing.T) {
	l := layered(t, codeCase{
		"bundled.yaml", head + "entries:\n- function: a.F\n  moves: none\n  reorders: true\n  shared_fields: [0, 1, 2]\n",
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {reorders: true, shared_fields: [1, 0]}\n",
	}, Options{})
	var got []string
	for _, r := range l.Redundant {
		got = append(got, r.Fact)
	}
	if want := []string{"reorders true", "shared_fields 0", "shared_fields 1"}; !slices.Equal(got, want) {
		t.Errorf("redundant = %q; want %q", got, want)
	}
}

func TestRowKeysRefused(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	for name, c := range map[string]struct{ row, want string }{
		"reorders not a bool":    {"moves: none\n  reorders: yes please\n", "E-value"},
		"one shared field":       {"moves: none\n  shared_fields: [0]\n", "it needs two or more"},
		"no shared field":        {"moves: none\n  shared_fields: []\n", "E-empty-list"},
		"a field twice":          {"moves: none\n  shared_fields: [1, 1]\n", "named once"},
		"a negative field":       {"moves: none\n  shared_fields: [-1, 0]\n", "a number from 0"},
		"a field that is a text": {"moves: none\n  shared_fields: [\"0\", 1]\n", "not a whole number"},
		"not a list":             {"moves: none\n  shared_fields: 0\n", "E-value"},
		"reorders alone":         {"reorders: true\n", ": E-no-current-form: reorders: "},
		"shared_fields alone":    {"shared_fields: [0, 1]\n", ": E-no-current-form: shared_fields: "},
		"every move checked":     {"moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: result0}]\n  reorders: true\n", ": E-no-current-form: reorders: "},
		"nothing but false":      {"reorders: false\n", "says nothing"},
	} {
		t.Run(name, func(t *testing.T) {
			// a value is refused when the file is loaded, a row that no rule can say when it is turned into rules
			file := userModel(entry + c.row)
			var err error
			if _, err = Load(file.files()); err == nil {
				_, err = lower(t, file, "m.yaml", Options{})
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v; want %q", err, c.want)
			}
		})
	}
}
