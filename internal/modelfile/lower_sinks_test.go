package modelfile

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// everySource picks every source that the analysis has.
const everySource = "{any_except: [store.read]}"

// oneRule is a rule file of one rule with one pair.
func oneRule(from, to, rest string) string {
	return "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: " + from + ", used_as: [" + to + "]}]\n" + rest
}

func ruled(rule, entry string) codeCase {
	return codeCase{"bundled-rules.yaml", rule, "m.yaml", head + "entries:\n- function: a.F\n  " + entry}
}

const sqlUse = "{label: sql.statement}"

func TestRuleSetOfAUse(t *testing.T) {
	const http = "{label: http.request.body}, {label: http.request}"
	allInput := "{any_except: [file.content]}"
	for _, c := range []struct {
		name  string
		files codeCase
		want  []model.Sink
	}{
		{"one argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{1}, Category: "sql"}}},
		{"every argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1}, {label: sql.statement, at: args}]\n"),
			[]model.Sink{{Symbol: "a.F", Category: "sql"}}},
		{"two arguments, a prefix", ruled(oneRule(everySource, "{label: sql.*}", ""), "used_as: [{label: sql.statement, at: arg2}, {label: sql.bind_value, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0, 2}, Category: "sql"}}},
		{"some sources", ruled(oneRule(allInput, sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "sql", Accepts: []string{"user_input"}}}},
		{"two rules at two arguments", ruled(oneRule(everySource, sqlUse, "- rule: path\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "sql"}, {Symbol: "a.F", Args: []int{1}, Category: "path"}}},
		{"no rule", ruled(oneRule(allInput, sqlUse, ""), "used_as: [{label: file.path, at: arg0}]\n"), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			rs, err := lower(t, c.files, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			var got []model.Sink
			for _, s := range rs.Sinks {
				s.Provenance = model.Provenance{}
				got = append(got, s)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
	t.Run("part of one current source", func(t *testing.T) {
		if _, err := lower(t, ruled(oneRule("["+http+"]", sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n"), "m.yaml", Options{}); err == nil {
			t.Error("no error")
		}
	})
}

func TestRuleSetRefusesAUse(t *testing.T) {
	const use = "used_as: [{label: sql.statement, at: arg0}]\n"
	plain := oneRule(everySource, sqlUse, "")
	two := plain + "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n"
	paths := plain + "- rule: path\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]\n"
	for _, c := range []struct {
		name  string
		files codeCase
		key   string
	}{
		{"two rules at one argument", ruled(paths, "used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg0}]\n"), "same arguments"},
		{"two rules at every argument", ruled(paths, "used_as: [{label: sql.statement, at: args}, {label: file.path, at: args}]\n"), "same arguments"},
		{"two rules", ruled(two, use), "more than one rule or pair"},
		{"the receiver", ruled(plain, "used_as: [{label: sql.statement, at: recv}]\n"), "used_as.at"},
		{"a field", ruled(plain, "used_as: [{label: sql.statement, at: arg0.Query}]\n"), "used_as.at"},
		{"a condition", ruled(plain, "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: [string]}]}]\n"), "only_when"},
		{"also reported", ruled(oneRule(everySource, sqlUse, "  also_report_when_checked: [url.host_fixed]\n"), use), "also_report_when_checked"},
		{"a source without a current name", ruled(oneRule("[{label: store.read}]", sqlUse, ""), use), "no name"},
		{"a type", codeCase{"bundled-rules.yaml", plain,
			"m.yaml", head + "entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n",
			"n.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.T\n  add:\n    " + use}, "not a use"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, c.files, "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), c.key) {
				t.Errorf("got %v, want an error about %q", err, c.key)
			}
		})
	}
}

func TestUnruledUses(t *testing.T) {
	l := layered(t, ruled(oneRule(everySource, sqlUse, ""),
		"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]\n"), Options{})
	got := l.UnruledUses()
	if len(got) != 1 || got[0].Name != "a.F" || got[0].Label != "file.path" || got[0].At != "arg1" {
		t.Errorf("got %+v", got)
	}
}
