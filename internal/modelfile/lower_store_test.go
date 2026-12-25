package modelfile

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const storedEntry = "entries:\n- function: a.F\n  "

const storedItem = "{label: store.read, at: args}"

func TestRuleSetOfStoredData(t *testing.T) {
	const set = "ruleset: a/b\n"
	const stored = "value_from: [" + storedItem + "]\n"
	const boundary = "propagators: [{symbol: a.F, pure: true, boundary: stored_data}]\n"
	const input = "sources: [{symbol: a.F, labels: [user_input]}]\n"
	for _, c := range []struct {
		name    string
		file    codeCase
		current string
	}{
		{"the two bundled rows of database/sql",
			bundledModel("entries:\n- function: (*database/sql.Row).Scan\n  moves: none\n  " + stored +
				"- function: (*database/sql.Rows).Scan\n  moves: none\n  " + stored),
			set + "propagators:\n- {symbol: (*database/sql.Row).Scan, pure: true, boundary: stored_data}\n" +
				"- {symbol: (*database/sql.Rows).Scan, pure: true, boundary: stored_data}\n"},
		{"no other origin beside another label",
			userModel(storedEntry + "moves: none\n  value_from: [{label: http.request, at: result0}, " + storedItem + "]\n"),
			set + input + boundary},
		{"another label at the same place",
			userModel(storedEntry + "moves: none\n  value_from: [{label: store.read, at: result0}, {label: http.request, at: result0}]\n"),
			set + input + boundary},
		{"another label at an argument, store.read at the result",
			userModel(storedEntry + "moves: none\n  value_from: [{label: http.request, at: arg0}, {label: store.read, at: result0}]\n"),
			set + "sources: [{symbol: a.F, out: [0], labels: [user_input]}]\n" + boundary},
		{"said twice",
			userModel(storedEntry + "moves: none\n  value_from: [" + storedItem + ", {label: store.read, at: result0}]\n"),
			set + boundary},
		{"a move",
			userModel(storedEntry + "moves: [{from: arg0, to: result0}]\n  " + stored),
			set + "propagators: [{symbol: a.F, flows: [{from: arg0, to: result0}], boundary: stored_data}]\n"},
		{"calls",
			userModel(storedEntry + "calls: [{function_at: arg0}]\n  " + stored),
			set + "propagators: [{symbol: a.F, calls: [{fn: arg0}], boundary: stored_data}]\n"},
		{"a move that a check does not cover",
			userModel(storedEntry + "moves: [{from: arg0, to: result0}, {from: arg0, to: arg1}]\n  " + stored +
				"  adds_check: [{label: checked.for_every_rule, at: result0}]\n"),
			set + "sanitizers: [{symbol: a.F, drops: [\"*\"], flows: [{from: arg0, to: result0}]}]\n" +
				"propagators: [{symbol: a.F, flows: [{from: arg0, to: arg1}], boundary: stored_data}]\n"},
		{"added by extend",
			codeCase{"bundled.yaml", head + storedEntry + "moves: none\n",
				"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: [{label: store.read, at: args}]}\n"},
			set + boundary},
	} {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

func TestStoredDataRefused(t *testing.T) {
	const needs = ": E-no-current-form: value_from: store.read needs"
	const inModel = "m.yaml:"
	for name, c := range map[string]struct{ row, want string }{
		"alone":                {storedEntry + "value_from: [" + storedItem + "]\n", needs},
		"beside another label": {storedEntry + "value_from: [{label: http.request, at: result0}, " + storedItem + "]\n", needs},
		"every move checked":   {storedEntry + "moves: [{from: arg0, to: result0}]\n  value_from: [" + storedItem + "]\n  adds_check: [{label: html.escaped, at: result0}]\n", needs},
		"a callback":           {storedEntry + "moves: none\n  callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0}]}]\n", `value_from.label: "store.read" has no name`},
		"a type":               {"entries:\n- type: a.T\n  value_from: [{label: store.read, as: parameter}]\n", `value_from.label: "store.read" has no name`},
		"a field":              {"entries:\n- field: a.T.F\n  value_from: [{label: store.read}]\n", `value_from.label: "store.read" has no name`},
		"with a store":         {storedEntry + "moves: none\n  value_from: [{label: store.read, at: result0, store: {name: db, key: {fixed: k}}}]\n", ": E-no-current-form: value_from.store: "},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := lower(t, userModel(c.row), "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), inModel) {
				t.Errorf("error = %v; want %s<line>: ... %q", err, inModel, c.want)
			}
		})
	}
}

// A rule cannot name store.read, which gives no origin. One that takes every source but it takes what it took before,
// and one that leaves another out, so picks it, takes the same as the current form.
func TestStoredDataInRules(t *testing.T) {
	const row = head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n  moves: none\n  value_from: [" + storedItem + "]\n"
	const current = "ruleset: a/b\npropagators: [{symbol: a.F, pure: true, boundary: stored_data}]\nsinks: [{symbol: a.F, args: [0], category: sql"
	for name, c := range map[string]struct{ from, accepts string }{
		"every label":                            {"[{label: \"*\"}]", ""},
		"every source but a prefix":              {"{any_except: [store.*]}", ""},
		"every source but it":                    {everySource, ""},
		"every source but the content of a file": {"{any_except: [file.content]}", ", accepts: [user_input]"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := lower(t, codeCase{"m.yaml", row, "bundled-rules.yaml", oneRule(c.from, sqlUse, "")}, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			want, err := model.Parse(strings.NewReader(current+c.accepts+"}]\n"), "want.yaml")
			if err != nil {
				t.Fatal(err)
			}
			if g, w := rules(got), rules(want); !reflect.DeepEqual(g, w) {
				t.Errorf("got\n%s\nwant\n%s", canonical(g), canonical(w))
			}
		})
	}
	for name, from := range map[string]string{
		"named":                         "[{label: store.read}]",
		"named beside":                  "[{label: http.request}, {label: store.read}]",
		"a prefix beside another label": "[{label: file.content}, {label: store.*}]",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := lower(t, codeCase{"m.yaml", row, "bundled-rules.yaml", oneRule(from, sqlUse, "")}, "m.yaml", Options{})
			if err == nil || !strings.HasPrefix(err.Error(), "bundled-rules.yaml:") || !strings.Contains(err.Error(), "store.read has no name") {
				t.Errorf("error = %v; want a line of the rule file about store.read", err)
			}
		})
	}
}

// A row that is cancelled marks nothing, and a user's row that leaves store.read out of the bundled one says so.
func TestStoredDataCancelled(t *testing.T) {
	const bundled = head + storedEntry + "moves: none\n  value_from: [" + storedItem + "]\n"
	rs, err := lower(t, codeCase{"bundled.yaml", bundled, "m.yaml", userHead + "entries:\n- cancel: a.F\n"}, "bundled.yaml", Options{})
	if err != nil || len(rs.Propagators) != 0 {
		t.Errorf("cancelled: %v, %v", rs, err)
	}
	l := layered(t, codeCase{"bundled.yaml", bundled, "m.yaml", userHead + storedEntry + "moves: none\n"}, Options{})
	if len(l.Overridden) != 1 || len(l.Overridden[0].Dropped) != 1 || !strings.HasPrefix(l.Overridden[0].Dropped[0], "value_from store.read") {
		t.Errorf("overridden = %+v", l.Overridden)
	}
}

// The `store` of a use that a rule is about is refused at the line of the row that writes it, whether the rule picks the
// use by its label or by naming the function and a place that takes the one of the use. A use that no rule is about is
// listed as unruled.
func TestStoreOfAUse(t *testing.T) {
	const (
		stored = "used_as: [{label: store.write, at: arg0, store: {name: db, key: {fixed: k}}}]"
		row    = "entries:\n- function: a.F\n  " + stored + "\n"
		extend = "entries:\n- extend: a.F\n  add: {" + stored + "}\n"
		base   = "entries:\n- function: a.F\n  moves: none\n"
	)
	bundled := func(body string) []string { return []string{"bundled.yaml", head + body} }
	user := func(body string) []string { return []string{"m.yaml", userHead + body} }
	for name, at := range map[string]struct {
		rule  string
		files [][]string
		at    string // the line that the error points to
	}{
		"by function, a bundled row":    {"{function: a.F, at: arg0}", [][]string{bundled(row)}, "bundled.yaml:4"},
		"by function, a user's row":     {"{function: a.F, at: arg0}", [][]string{user(row)}, "m.yaml:4"},
		"by function, an extend":        {"{function: a.F, at: arg0}", [][]string{bundled(base), user(extend)}, "m.yaml:4"},
		"by function, every argument":   {"{function: a.F, at: args}", [][]string{user(row)}, "m.yaml:4"},
		"by label":                      {"{label: store.write}", [][]string{user(row)}, "m.yaml:4"},
		"by label and by function":      {"{label: store.write}, {function: a.F, at: arg0}", [][]string{user(row)}, "m.yaml:4"},
		"another place":                 {"{function: a.F, at: arg1}", [][]string{user(row)}, ""},
		"a part of the place":           {"{function: a.F, at: arg0.Name}", [][]string{user(row)}, ""},
		"another function at the place": {"{function: a.G, at: arg0}", [][]string{user(row)}, ""},
	} {
		files := codeCase{"bundled-rules.yaml", oneRule(everySource, at.rule, "")}
		for _, f := range at.files {
			files = append(files, f...)
		}
		l, _, err := layer(t, files, Options{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// the file of the row, which an extend adds to
		_, err = l.RuleSet(FileID{Name: at.files[0][0], Bundled: strings.HasPrefix(at.files[0][0], "bundled")})
		if at.at == "" {
			u := l.UnruledUses()
			if err != nil || len(u) != 1 || u[0].Label != "store.write" {
				t.Errorf("%s: the use is not left to UnruledUses: %v, %+v", name, err, u)
			}
			continue
		}
		want := at.at + ": E-no-current-form: store: "
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
		if u := l.UnruledUses(); len(u) != 0 {
			t.Errorf("%s: a use that a rule is about is listed as unruled: %+v", name, u)
		}
	}
}
