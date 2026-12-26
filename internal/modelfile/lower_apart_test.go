package modelfile

import (
	"slices"
	"strings"
	"testing"
)

// Two rules at two arguments of a bundled function, one of them by name, stay two sinks, each with its own sources,
// whatever labels a user declares: a redirect takes them and xss does not.
func TestRulesApartAtANamedArgument(t *testing.T) {
	const ruleFile = "rules:\n" +
		"- rule: open_redirect\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: http.redirect_location}]}]\n" +
		"- rule: xss\n  pairs: [{pair: input, value_from: [{label: http.*}, {label: rpc.*}, {label: cli.*}, {label: vcs.*}, {label: archive.entry_name}, {label: validation.target}], used_as: [{label: html.response_body}]}]\n"
	// extends gives a rule a source of the user's own
	extends := func(rule, use, label string) string {
		return "- extend: " + rule + "\n  add:\n    pairs: [{pair: mine, value_from: [{label: " + label + "}], used_as: [{label: " + use + "}]}]\n"
	}
	toXSS := func(label string) string { return extends("xss", "html.response_body", label) }
	const one, two = "acme/queue.one", "acme/queue.two"
	for _, c := range []struct {
		name          string
		labels        []string
		extend        string
		redirect, xss []string
	}{
		{"same sources", nil, "", []string{"user_input"}, []string{"user_input"}},
		{"same sources, one label", []string{one}, toXSS(one), []string{one, "user_input"}, []string{one, "user_input"}},
		{"same sources, two labels", []string{one, two}, toXSS("acme/*"), []string{one, two, "user_input"}, []string{one, two, "user_input"}},
		{"one takes it", []string{one}, "", []string{one, "user_input"}, []string{"user_input"}},
		{"one takes both", []string{one, two}, "", []string{one, two, "user_input"}, []string{"user_input"}},
		// every name of the analysis for a rule that takes all of them is no list: every value
		{"both differ, one label", []string{one}, toXSS(one) + extends("open_redirect", "http.redirect_location", "file.content"), nil, []string{one, "user_input"}},
		{"both differ, two labels", []string{one, two}, toXSS(two), []string{one, two, "user_input"}, []string{two, "user_input"}},
	} {
		for _, location := range []string{"arg0", "named.location"} {
			t.Run(c.name+" at "+location, func(t *testing.T) {
				files := codeCase{
					"bundled-rules.yaml", ruleFile,
					"bundled.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: http.redirect_location, at: " + location + "}, {label: html.response_body, at: named.body}]\n",
				}
				if len(c.labels) > 0 {
					var declared []string
					for _, l := range c.labels {
						declared = append(declared, "{name: "+l+", means: x}")
					}
					files = append(files, "m.yaml", userHead+"labels: {value_from: ["+strings.Join(declared, ", ")+"]}\n"+
						"entries:\n- function: c.Load\n  value_from: [{label: "+c.labels[0]+", at: result0}]\n")
				}
				if c.extend != "" {
					files = append(files, "r.yaml", "rules:\n"+c.extend)
				}
				rs, err := lower(t, files, "bundled.yaml", Options{})
				if err != nil {
					t.Fatal(err)
				}
				got := map[string][]string{}
				for _, s := range rs.Sinks {
					got[s.Category] = s.Accepts
				}
				if len(rs.Sinks) != 2 || !slices.Equal(got["open_redirect"], c.redirect) || !slices.Equal(got["xss"], c.xss) {
					t.Errorf("sinks = %+v, want open_redirect %q and xss %q", rs.Sinks, c.redirect, c.xss)
				}
			})
		}
	}
}

// Where a call can bring two sinks to the same positions, rules that take different sources are still refused.
func TestRulesNotApart(t *testing.T) {
	const ruleFile = "rules:\n" +
		"- rule: a\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n" +
		"- rule: b\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]\n"
	for name, at := range map[string][]string{
		"the same name":                     {"named.x", "named.x"},
		"two parts of one name":             {"named.x.A", "named.x.B"},
		"the same position and a name more": {"arg0", "arg0", "named.x"},
		"every argument beside a name":      {"args", "named.x"},
		"the receiver and a name more":      {"recv.A", "recv.A", "named.x"},
		"variadic arguments and a name":     {"varargs", "varargs", "named.x"},
	} {
		t.Run(name, func(t *testing.T) {
			uses := []string{"{label: sql.statement, at: " + at[0] + "}", "{label: file.path, at: " + at[1] + "}"}
			for _, more := range at[2:] {
				uses = append(uses, "{label: sql.statement, at: "+more+"}")
			}
			files := codeCase{"bundled-rules.yaml", ruleFile, "bundled.yaml", head + "entries:\n- function: a.F\n  used_as: [" + strings.Join(uses, ", ") + "]\n"}
			if _, err := lower(t, files, "bundled.yaml", Options{}); err == nil || !strings.Contains(err.Error(), "take different sources") {
				t.Errorf("got %v", err)
			}
		})
	}
}
