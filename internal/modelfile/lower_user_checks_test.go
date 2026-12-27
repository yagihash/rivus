package modelfile

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A user's check that rules name hides from those rules and no others, whatever it is on and however the rules came to
// name it.
func TestRuleSetOfAUsersCheck(t *testing.T) {
	const check = "acme/check.cleaned"
	const flags = "labels: {checks: [{name: " + check + ", means: x}]}\nentries:\n- function: a.F\n  "
	rule := func(id, rest string) string {
		return "- rule: " + id + "\n  pairs: [{pair: input, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n" + rest
	}
	hides := "  not_reported_when_checked: [" + check + "]\n"
	extend := func(id string) string {
		return "- extend: " + id + "\n  add: {not_reported_when_checked: [" + check + "]}\n"
	}
	// `other` names no check, so it keeps reporting
	bundled := "rules:\n" + rule("sql", "") + rule("ssrf", "") + rule("other", "")
	for _, on := range []struct {
		name, moves string
		flow        model.Flow
	}{
		{"a result", "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: " + check + ", at: result0}]\n",
			model.Flow{From: "arg0", To: "result0"}},
		{"an argument", "moves: [{from: arg1, to: arg0}]\n  adds_check: [{label: " + check + ", at: arg0}]\n",
			model.Flow{From: "arg1", To: "arg0"}},
	} {
		for _, by := range []struct {
			name  string
			rules []string // the files of the rules, after the model file
			want  []string
		}{
			{"an extend of one bundled rule", []string{"bundled-rules.yaml", bundled, "r.yaml", "rules:\n" + extend("sql")}, []string{"sql"}},
			{"an extend of two bundled rules", []string{"bundled-rules.yaml", bundled, "r.yaml", "rules:\n" + extend("sql") + extend("ssrf")}, []string{"sql", "ssrf"}},
			{"one rule of the user", []string{"r.yaml", "rules:\n" + rule("sql", hides) + rule("other", "")}, []string{"sql"}},
			{"two rules of the user", []string{"r.yaml", "rules:\n" + rule("sql", hides) + rule("ssrf", hides) + rule("other", "")}, []string{"sql", "ssrf"}},
		} {
			t.Run(on.name+", "+by.name, func(t *testing.T) {
				files := append(codeCase{"m.yaml", head + flags + on.moves}, by.rules...)
				rs, err := lower(t, files, "m.yaml", Options{})
				if err != nil {
					t.Fatal(err)
				}
				if len(rs.Sanitizers) != 1 || rs.Sanitizers[0].Neutralises == nil {
					t.Fatalf("sanitizers = %+v", rs.Sanitizers)
				}
				s := rs.Sanitizers[0]
				if got := *s.Neutralises; !slices.Equal(got, by.want) {
					t.Errorf("neutralises %v, want %v", got, by.want)
				}
				if !reflect.DeepEqual(s.Adds, []string{check}) || !reflect.DeepEqual(s.Flows, []model.Flow{on.flow}) {
					t.Errorf("adds %v flows %v", s.Adds, s.Flows)
				}
			})
		}
	}
	t.Run("a check that no model declares", func(t *testing.T) {
		_, err := Load([]File{{Name: "r.yaml", Data: []byte("rules:\n" + rule("sql", hides))}})
		if err == nil || !strings.Contains(err.Error(), string(CodeUnknownLabel)) {
			t.Errorf("got %v, want %s", err, CodeUnknownLabel)
		}
	})
}

// The sanitizers of the Go zoo, written as a model file and a rule file with checks of the user's own, make the
// sanitizers that the rule file of the zoo makes, but for the names of the checks.
func TestRuleSetOfTheZooChecks(t *testing.T) {
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join("../../testdata/zoo-go", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	zoo, err := lower(t, codeCase{"bundled-rules.yaml", read("../../internal/model/builtin/rules/default-rules.yaml"), "rules.yaml", read("rules.yaml"), "rules.rules.yaml", read("rules.rules.yaml")}, "rules.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	// the name of each check in the zoo, and the function that adds it
	names := map[string]string{"cleaned_cmd": "CleanCmd", "cleaned_sql": "CleanSQL", "cleaned_url": "CleanURL"}
	entries := "labels:\n  checks:\n"
	for name := range names {
		entries += "  - {name: zoo/check." + name + ", means: x}\n"
	}
	entries += "entries:\n"
	for name, function := range names {
		entries += "- function: zoo/mark." + function + "\n  moves: [{from: args, to: result}]\n" +
			"  adds_check: [{label: zoo/check." + name + ", at: result, only_on_values_from: " + allUserInput() + "}]\n"
	}
	rule := func(id string, checks ...string) string {
		return "- rule: " + id + "\n  pairs: [{pair: input, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n" +
			"  not_reported_when_checked: [" + strings.Join(checks, ", ") + "]\n"
	}
	got, err := lower(t, codeCase{"m.yaml", head + entries, "r.yaml", "rules:\n" +
		rule("command_injection", "zoo/check.cleaned_cmd") + rule("sql_injection", "zoo/check.cleaned_sql") +
		rule("ssrf", "zoo/check.cleaned_url") + rule("open_redirect", "zoo/check.cleaned_url")}, "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	type check struct {
		drops, adds, neutralises []string
		flows                    []model.Flow
	}
	checks := func(rs *model.RuleSet, rename func(string) string) map[string]check {
		out := map[string]check{}
		for _, s := range rs.Sanitizers {
			function, ok := strings.CutPrefix(s.Symbol, "zoo/mark.")
			if !ok || len(s.Adds) != 1 || names[rename(s.Adds[0])] != function {
				continue
			}
			neutralises := slices.Sorted(slices.Values(*s.Neutralises))
			out[function] = check{s.Drops, []string{rename(s.Adds[0])}, neutralises, s.FlowsFor(false)}
		}
		return out
	}
	want := checks(zoo, func(s string) string { return strings.TrimPrefix(s, "migrated/check.") })
	if len(want) != len(names) {
		t.Fatalf("the zoo has %v", want)
	}
	if have := checks(got, func(s string) string { return strings.TrimPrefix(s, "zoo/check.") }); !reflect.DeepEqual(have, want) {
		t.Errorf("got %+v, want %+v", have, want)
	}
}
