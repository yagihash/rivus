package modelfile

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const matchRow = "entries:\n- function: \"(a.I).M\"\n  match: implementations\n"

// Every rule that a row with `match: implementations` makes is one of the old format with the same key.
func TestMatchImplementations(t *testing.T) {
	const old = "ruleset: a/b\n"
	at := "{symbol: \"(a.I).M\", match: implementations"
	for _, c := range []struct{ name, row, old string }{
		{"a result", "  value_from: [{label: http.request, at: result}]\n",
			"sources: [" + at + ", labels: [user_input]}]\n"},
		{"an argument", "  value_from: [{label: http.request, at: arg1}]\n",
			"sources: [" + at + ", out: [1], labels: [user_input]}]\n"},
		{"a parameter", "  value_from: [{label: http.request, at: arg0, as: parameter}]\n",
			"sources: [" + at + ", kind: param, params: [0], labels: [user_input]}]\n"},
		{"moves", "  moves: [{from: arg0, to: result0}]\n",
			"propagators: [" + at + ", flows: [{from: arg0, to: result0}]}]\n"},
		{"no moves", "  moves: none\n  reorders: true\n",
			"propagators: [" + at + ", pure: true, reorders: true}]\n"},
		{"a check", "  moves: [{from: arg0, to: result0}]\n  adds_check: [{label: checked.for_every_rule, at: result0}]\n",
			"sanitizers: [" + at + ", allow_sanitizer_expansion: true, drops: [\"*\"], flows: [{from: arg0, to: result0}]}]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			same(t, userModel(matchRow+c.row), old+c.old)
		})
	}
}

// The sink that a rule names by the function of the row, and what an `extend` adds to the row, are the row's too.
func TestMatchImplementationsReachesTheRulesAndExtends(t *testing.T) {
	c := userModel(matchRow + "  moves: none\n")
	c = append(c,
		"r.yaml", "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: \"*\"}], used_as: [{function: \"(a.I).M\", at: arg0}]}]\n",
		"x.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: \"(a.I).M\"\n  add: {value_from: [{label: http.request, at: result}]}\n")
	rs, err := lower(t, c, "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range rs.Sources {
		got = append(got, "source "+s.Match)
	}
	for _, s := range rs.Sinks {
		got = append(got, "sink "+s.Match)
	}
	for _, p := range rs.Propagators {
		got = append(got, "propagator "+p.Match)
	}
	m := " " + model.MatchImplementations
	if want := []string{"source" + m, "sink" + m, "propagator" + m}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestMatchRefused(t *testing.T) {
	row := func(function, rest string) codeCase {
		return userModel("entries:\n- function: \"" + function + "\"\n  moves: none\n  " + rest + "\n")
	}
	const match = "match: implementations"
	for _, c := range []struct {
		name string
		file codeCase
		want []string
	}{
		{"exact", row("(a.I).M", "match: exact"), []string{"m.yaml:6: E-value", "not known"}},
		{"empty", row("(a.I).M", "match: \"\""), []string{"m.yaml:6: E-", "match"}},
		{"a list", row("(a.I).M", "match: [implementations]"), []string{"m.yaml:6: E-", "match"}},
		{"dart", codeCase{"m.yaml", "model: a/b\nlanguage: dart\nentries:\n- function: \"(a.I).M\"\n  moves: none\n  " + match + "\n"}, []string{"m.yaml:6: E-value", "only for Go"}},
		{"bundled", bundledModel("entries:\n- function: \"(a.I).M\"\n  moves: none\n  " + match + "\n"), []string{"bundled.yaml:6: E-value", "bundled file"}},
		{"rust", codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: \"(a.I).M\"\n  moves: none\n  " + match + "\n"}, []string{"m.yaml:6: E-value", "only for Go"}},
		{"a function of a package", row("a.F", match), []string{"m.yaml:4: E-value", "not the method of an interface"}},
		{"a method of a pointer", row("(*a.T).M", match), []string{"m.yaml:4: E-value", "not the method of an interface"}},
		{"any major", row("(a.io/m/v*.I).M", match), []string{"m.yaml:4: E-value", "/v*"}},
		{"a type row", userModel("entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n  " + match + "\n"), []string{"m.yaml:6: E-unknown-field", `"match"`}},
		{"a field row", userModel("entries:\n- field: a.T.F\n  value_from: [{label: http.request}]\n  " + match + "\n"), []string{"m.yaml:6: E-unknown-field", `"match"`}},
		{"an extend", userModel("entries:\n- function: a.F\n  moves: none\n- extend: a.F\n  add: {reorders: true}\n  " + match + "\n"), []string{"E-unknown-field", `"match"`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Load(c.file.files())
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

// The analysis does not copy a row of calls or a callback source to the implementations, so they are not left out in
// silence: the file is refused, also where an `extend` brings them.
func TestMatchRefusesWhatDoesNotReachImplementations(t *testing.T) {
	const calls, callbacks = "calls: [{function_at: arg0}]", "callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0}]}]"
	extend := "- extend: \"(a.I).M\"\n  add: {" + calls + "}\n"
	for _, c := range []struct{ name, rows, key string }{
		{"calls", "  " + calls + "\n", "calls"},
		{"callbacks", "  " + callbacks + "\n", "callbacks"},
		{"calls of an extend", "  moves: none\n" + extend, "calls"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, userModel(matchRow+c.rows), "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), "E-no-current-form") || !strings.Contains(err.Error(), c.key+": it does not reach") {
				t.Errorf("%v", err)
			}
			// without the key the row is said as it is written
			without := strings.Replace(matchRow, "  match: implementations\n", "", 1)
			if _, err := lower(t, userModel(without+c.rows), "m.yaml", Options{}); err != nil {
				t.Errorf("without match: %v", err)
			}
		})
	}
}

// In a file that replaces the body of a function the other rows keep theirs, which the implementations of a row with
// `match` would take from it, also where the file replaces their type: the row has to say which it is.
func TestMatchBesideAReplacedFunction(t *testing.T) {
	const rows = "- function: a.F\n  moves: [{from: arg0, to: result0}]\n- function: \"(a.I).M\"\n  match: implementations\n  moves: [{from: arg0, to: result0}]\n"
	file := func(bodies string) codeCase {
		return userModel("bodies: {reason: r, " + bodies + "}\nentries:\n" + rows)
	}
	_, err := lower(t, file("replaced_by_rows: [{function: a.F}, {type: a.T}]"), "m.yaml", Options{})
	if err == nil || !strings.Contains(err.Error(), "m.yaml:3: E-no-current-form") || !strings.Contains(err.Error(), "a row with `match`") {
		t.Errorf("%v", err)
	}
	for bodies, reads := range map[string]bool{
		"replaced_by_rows: [{function: a.F}, {function: \"(a.I).M\"}]":                false,
		"replaced_by_rows: [{function: a.F}], read_anyway: [{function: \"(a.I).M\"}]": true,
	} {
		rs, err := lower(t, file(bodies), "m.yaml", Options{})
		if err != nil {
			t.Fatalf("%s: %v", bodies, err)
		}
		i := slices.IndexFunc(rs.Propagators, func(p model.Propagator) bool { return p.Symbol == "(a.I).M" })
		if p := rs.Propagators[i]; p.ReadsBody != reads || p.Match != model.MatchImplementations {
			t.Errorf("%s: %+v", bodies, p)
		}
	}
}
