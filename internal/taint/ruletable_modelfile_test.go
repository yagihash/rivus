package taint

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sites"
)

const layeredModel = `model: a/b
language: go
entries:
- function: a.Query
  used_as: [{label: sql.statement, at: arg0}]
- function: a.Write
  used_as: [{label: html.response_body, at: arg1}]
- function: a.Open
  used_as: [{label: file.path, at: args}]
- function: a.Run
  used_as: [{label: process.program, at: arg0}]
- function: a.Escape
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: html.escaped, at: result0}]
- function: a.Encode
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: json.encoded, at: result0}]
`

const layeredRules = `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}]
- rule: xss
  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: html.*}]}]
  not_reported_when_checked: [html.escaped]
- rule: path_traversal
  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]
  not_reported_when_checked: [html.escaped, json.encoded]
`

const currentForm = `ruleset: a/b
sinks:
- {symbol: a.Query, args: [0], category: sql_injection, accepts: [user_input]}
- {symbol: a.Write, args: [1], category: xss}
- {symbol: a.Open, category: path_traversal}
sanitizers:
- {symbol: a.Escape, drops: [user_input, file_content], adds: [html_escaped], neutralises: [path_traversal, xss], flows: [{from: arg0, to: result0}]}
- {symbol: a.Encode, drops: [user_input, file_content], adds: [json_escaped], neutralises: [path_traversal], flows: [{from: arg0, to: result0}]}
`

// useSites are a sink site for each argument, up to the third, that a sink of the rules is at.
func useSites(rules *model.Rules) []*sites.Site {
	var out []*sites.Site
	for _, symbol := range []string{"a.Query", "a.Write", "a.Open", "a.Run", "a.Raw"} {
		for arg := range 3 {
			site := &sites.Site{ID: symbol + "/" + strconv.Itoa(arg), Role: sites.RoleSink}
			every := false
			for _, s := range rules.Sinks[symbol] {
				if len(s.Args) > 0 && !slices.Contains(s.Args, arg) {
					continue
				}
				site.Categories = append(site.Categories, s.Category)
				site.Labels = append(site.Labels, s.Accepts...)
				every = every || len(s.Accepts) == 0
			}
			if every {
				site.Labels = nil
			}
			if len(site.Categories) > 0 {
				out = append(out, site)
			}
		}
	}
	return out
}

// layeredSets are the rule sets of the files, those whose name starts with `bundled` as the ones that rivus embeds.
func layeredSets(t *testing.T, files map[string]string) []*model.RuleSet {
	t.Helper()
	var in []modelfile.File
	for _, name := range slices.Sorted(maps.Keys(files)) {
		in = append(in, modelfile.File{Name: name, Data: []byte(files[name]), Bundled: strings.HasPrefix(name, "bundled")})
	}
	set, err := modelfile.Load(in)
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var out []*model.RuleSet
	for _, f := range in {
		rs, err := layered.RuleSet(modelfile.FileID{Name: f.Name, Bundled: f.Bundled})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, rs)
	}
	return out
}

// sameTable checks that the rule table says the same of the layered files and of the current form, that both make a
// finding somewhere and, unless every label is one everywhere, stop one somewhere.
func sameTable(t *testing.T, files map[string]string, currentForm string) {
	t.Helper()
	current, err := model.Parse(strings.NewReader(currentForm), "current.yaml")
	if err != nil {
		t.Fatal(err)
	}
	answers := func(sets ...*model.RuleSet) []string {
		rules := model.Merge(sets...)
		found := useSites(rules)
		table := newRuleTable(rules, &sites.Result{Sites: found})
		var out []string
		for _, s := range found {
			for _, label := range []string{"user_input", "file_content", "a/queue.message", "html_escaped", "json_escaped", "html_escaped&json_escaped"} {
				out = append(out, s.ID+" "+label+" "+strconv.FormatBool(table.finds(s.ID, label)))
			}
		}
		return out
	}
	got, want := answers(layeredSets(t, files)...), answers(current)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, answer := range []string{" true", " false"} {
		if !slices.ContainsFunc(want, func(a string) bool { return strings.HasSuffix(a, answer) }) {
			t.Error("no answer is" + answer)
		}
	}
}

// Rules written as the two kinds of files say what the same rules in one rule set say: the same arguments are uses, and
// the table finds the same labels there.
func TestRuleTableOfLayeredFiles(t *testing.T) {
	sameTable(t, map[string]string{"m.yaml": layeredModel, "r.yaml": layeredRules}, currentForm)
}

const (
	queryModel = `model: a/b
language: go
entries:
- function: a.Query
  used_as: [{label: sql.statement, at: arg0}]
- function: a.Escape
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: html.escaped, at: result0}]
`
	inputRule = `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}]
`
	logRule = `- rule: log_injection
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.*}]}]
  not_reported_when_checked: [html.escaped]
`
	escape = `sanitizers:
- {symbol: a.Escape, drops: [user_input, file_content], adds: [html_escaped], neutralises: [%s], flows: [{from: arg0, to: result0}]}
`
)

func TestRuleTableOfRulesAndPairs(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		sinks string
		hides string // the rules that a.Escape hides from
	}{
		{"two rules at one argument", map[string]string{"bundled.yaml": inputRule + logRule},
			`- {symbol: a.Query, args: [0], category: sql_injection, accepts: [user_input]}
- {symbol: a.Query, args: [0], category: log_injection, accepts: [user_input]}
`, "log_injection"},
		{"two pairs", map[string]string{"bundled.yaml": `rules:
- rule: sql_injection
  pairs:
  - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}
  - pair: files
    value_from: [{label: file.content}]
    used_as: [{function: a.Query, at: arg0}, {function: a.Raw, at: arg1}]
  not_reported_when_checked: [html.escaped]
`},
			`- {symbol: a.Query, args: [0], category: sql_injection}
- {symbol: a.Raw, args: [1], category: sql_injection, accepts: [file_content]}
`, "sql_injection"},
		{"a rule extended", map[string]string{"bundled.yaml": inputRule, "r.yaml": `rules:
- extend: sql_injection
  add:
    to_pair:
      input: {used_as: [{function: a.Raw, at: arg0}]}
    pairs: [{pair: files, value_from: [{label: file.content}], used_as: [{label: sql.statement}]}]
    not_reported_when_checked: [html.escaped]
`},
			`- {symbol: a.Query, args: [0], category: sql_injection}
- {symbol: a.Raw, args: [0], category: sql_injection, accepts: [user_input]}
`, "sql_injection"},
		{"a rule cancelled", map[string]string{"bundled.yaml": inputRule + logRule, "r.yaml": "rules:\n- cancel: log_injection\n"},
			`- {symbol: a.Query, args: [0], category: sql_injection, accepts: [user_input]}
`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.files["m.yaml"] = queryModel
			sameTable(t, c.files, "ruleset: a/b\nsinks:\n"+c.sinks+fmt.Sprintf(escape, c.hides))
		})
	}
}

// A label that the user declares is a source like the bundled ones: a pair takes it if it picks it, by `any_except`, by
// its name or by a prefix, and a pair that lists bundled labels only does not. The table answers as for the same rules
// in one rule set.
func TestRuleTableOfAUsersLabel(t *testing.T) {
	const own = `labels: {value_from: [{name: a/queue.message, means: a message of the queue}]}
`
	const bundledOnly = `[{label: http.*}, {label: rpc.*}, {label: cli.*}, {label: archive.entry_name}, {label: vcs.*}, {label: validation.target}]`
	const escape = `sanitizers:
- {symbol: a.Escape, drops: [a/queue.message, user_input, file_content], adds: [html_escaped], neutralises: [%s], flows: [{from: arg0, to: result0}]}
`
	for _, c := range []struct {
		name, from string
		accepts    string
	}{
		{"all but one", `{any_except: [file.content]}`, "accepts: [a/queue.message, user_input]"},
		{"all", `{any_except: [store.read]}`, ""},
		{"by name", `[{label: a/queue.message}]`, "accepts: [a/queue.message]"},
		{"by prefix", `[{label: a/queue.*}, {label: file.content}]`, "accepts: [a/queue.message, file_content]"},
		{"bundled only", bundledOnly, "accepts: [user_input]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sameTable(t, map[string]string{"m.yaml": own + queryModel, "r.yaml": `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: ` + c.from + `, used_as: [{label: sql.statement}]}]
  not_reported_when_checked: [html.escaped]
`},
				"ruleset: a/b\nsinks:\n- {symbol: a.Query, args: [0], category: sql_injection, "+c.accepts+"}\n"+fmt.Sprintf(escape, "sql_injection"))
		})
	}
}
