package modelfile

import (
	"slices"
	"strings"
	"testing"
)

const fieldRow = "entries:\n- field: a.T.F\n  value_from: [{label: http.request}]\n"

func TestRuleSetOfFieldRows(t *testing.T) {
	const set = "ruleset: a/b\n"
	const one = set + "sources: [{kind: field, field: a.T.F, labels: [user_input]}]\n"
	extend := func(of, add string) string {
		return "model: c/d\nlanguage: go\nentries:\n- extend: " + of + "\n  add: " + add + "\n"
	}
	cancel := func(of string) string { return "model: c/d\nlanguage: go\nentries:\n- cancel: " + of + "\n" }
	const typeRow = "- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n"
	cases := []struct {
		name    string
		file    codeCase
		current string
	}{
		{"a user's file", userModel(fieldRow), one},
		{"a bundled file", bundledModel(fieldRow), one},
		{"two labels of two names",
			userModel("entries:\n- field: a.T.F\n  value_from: [{label: http.request}, {label: file.content}]\n"),
			set + "sources: [{kind: field, field: a.T.F, labels: [file_content, user_input]}]\n"},
		{"extend adds a label",
			codeCase{"bundled.yaml", head + fieldRow, "m.yaml", extend("a.T.F", "{value_from: [{label: file.content}]}")},
			set + "sources: [{kind: field, field: a.T.F, labels: [file_content, user_input]}]\n"},
		{"cancel takes the one field",
			codeCase{"bundled.yaml", head + fieldRow + "- field: a.T.G\n  value_from: [{label: http.request}]\n" + typeRow, "m.yaml", cancel("a.T.F")},
			set + "sources: [{kind: param_type, type: a.T, labels: [user_input]}, {kind: field, field: a.T.G, labels: [user_input]}]\n"},
		{"cancel of the type leaves the field",
			codeCase{"bundled.yaml", head + fieldRow + typeRow, "m.yaml", cancel("a.T")},
			one},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

// A user's field row replaces the bundled one, as with the rows of functions and types.
func TestUserFieldRowReplacesTheBundled(t *testing.T) {
	l := layered(t, codeCase{
		"bundled.yaml", head + fieldRow,
		"m.yaml", userHead + "entries:\n- field: a.T.F\n  value_from: [{label: file.content}]\n",
	}, Options{})
	if len(l.Rows) != 1 || l.Rows[0].Kind != RowField || len(l.Overridden) != 1 || !slices.Equal(l.Overridden[0].Dropped, []string{"value_from http.request"}) {
		t.Errorf("rows %d, overridden %+v", len(l.Rows), l.Overridden)
	}
}

// A field row makes no sinks: a rule that names a function of the same name gives them as with no row.
func TestFunctionNamedLikeAFieldRow(t *testing.T) {
	files := codeCase{
		"bundled-rules.yaml", oneRule(everySource, "{function: a.T.F, at: arg0}", ""),
		"m.yaml", head + fieldRow,
	}
	for file, want := range map[string]int{"bundled-rules.yaml": 1, "m.yaml": 0} {
		rs, err := lower(t, files, file, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.Sinks) != want {
			t.Errorf("%s: sinks %+v, want %d", file, rs.Sinks, want)
		}
	}
}

// Of a function row and a field row of one name, a cancel takes the function out.
func TestCancelOfAFunctionAndAFieldOfOneName(t *testing.T) {
	same(t, codeCase{
		"bundled.yaml", head + fieldRow + "- function: a.T.F\n  value_from: [{label: http.request, at: result}]\n",
		"m.yaml", "model: c/d\nlanguage: go\nentries:\n- cancel: a.T.F\n",
	}, "ruleset: a/b\nsources: [{kind: field, field: a.T.F, labels: [user_input]}]\n")
}

func TestFieldRowsRefuse(t *testing.T) {
	entry := func(body string) codeCase { return userModel("entries:\n" + body) }
	extend := func(of, add string) codeCase {
		return codeCase{
			"bundled.yaml", head + fieldRow + "- function: a.F\n  moves: none\n",
			"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: " + of + "\n  add:\n    " + add + "\n",
		}
	}
	cases := []struct {
		name string
		file codeCase
		want []string
	}{
		{"at", entry("- field: a.T.F\n  value_from: [{label: http.request, at: result}]\n"), []string{"m.yaml:5: E-unknown-field", `"at"`}},
		{"as", entry("- field: a.T.F\n  value_from: [{label: http.request, as: parameter}]\n"), []string{"m.yaml:5: E-unknown-field", `"as"`}},
		{"another key", entry("- field: a.T.F\n  value_from: [{label: http.request}]\n  moves: none\n"), []string{"m.yaml:6: E-unknown-field", `"moves"`}},
		{"no value_from", entry("- field: a.T.F\n"), []string{"m.yaml:4: E-missing-field", "value_from"}},
		{"two rows", entry("- field: a.T.F\n  value_from: [{label: http.request}]\n- field: a.T.F\n  value_from: [{label: file.content}]\n"), []string{"m.yaml:6: E-duplicate-row"}},
		{"at added to a field", extend("a.T.F", "value_from: [{label: file.content, at: result}]"), []string{"m.yaml:6: E-unknown-field", "take `at` out"}},
		{"another key added to a field", extend("a.T.F", "moves: none"), []string{"m.yaml:4: E-unknown-field", "only value_from"}},
		{"no at added to a function", extend("a.F", "value_from: [{label: file.content}]"), []string{"m.yaml:6: E-missing-field", "add `at:`"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := layer(t, c.file, Options{})
			if err == nil {
				t.Fatal("accepted")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%v: no %q", err, w)
				}
			}
		})
	}
}
