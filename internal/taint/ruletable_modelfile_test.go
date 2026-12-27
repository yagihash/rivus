package taint

import (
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

// sameTable checks what the rule table says of the layered files: want has, for each sink site, the labels that it finds
// there.
func sameTable(t *testing.T, files map[string]string, want map[string]string) {
	t.Helper()
	rules := model.Merge(layeredSets(t, files)...)
	found := useSites(rules)
	table := newRuleTable(rules, &sites.Result{Sites: found})
	got := map[string]string{}
	for _, s := range found {
		var labels []string
		for _, label := range []string{"user_input", "file_content", "a/queue.message", "html_escaped", "json_escaped", "html_escaped&json_escaped"} {
			if table.finds(s.ID, label) {
				labels = append(labels, label)
			}
		}
		got[s.ID] = strings.Join(labels, " ")
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Rules written as the two kinds of files make their uses of the arguments, and the table finds there what the rules say.
func TestRuleTableOfLayeredFiles(t *testing.T) {
	const every = "user_input file_content a/queue.message"
	sameTable(t, map[string]string{"m.yaml": layeredModel, "r.yaml": layeredRules}, map[string]string{
		"a.Query/0": "user_input html_escaped json_escaped html_escaped&json_escaped",
		"a.Write/1": every + " json_escaped",
		"a.Open/0":  every, "a.Open/1": every, "a.Open/2": every,
	})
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
)

func TestRuleTableOfRulesAndPairs(t *testing.T) {
	const all = "user_input file_content a/queue.message json_escaped html_escaped&json_escaped"
	for _, c := range []struct {
		name  string
		files map[string]string
		want  map[string]string
	}{
		{"two rules at one argument", map[string]string{"bundled.yaml": inputRule + logRule},
			map[string]string{"a.Query/0": "user_input html_escaped"}},
		{"two pairs", map[string]string{"bundled.yaml": `rules:
- rule: sql_injection
  pairs:
  - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}
  - pair: files
    value_from: [{label: file.content}]
    used_as: [{function: a.Query, at: arg0}, {function: a.Raw, at: arg1}]
  not_reported_when_checked: [html.escaped]
`},
			map[string]string{"a.Query/0": all, "a.Raw/1": "file_content"}},
		{"a rule extended", map[string]string{"bundled.yaml": inputRule, "r.yaml": `rules:
- extend: sql_injection
  add:
    to_pair:
      input: {used_as: [{function: a.Raw, at: arg0}]}
    pairs: [{pair: files, value_from: [{label: file.content}], used_as: [{label: sql.statement}]}]
    not_reported_when_checked: [html.escaped]
`},
			map[string]string{"a.Query/0": all, "a.Raw/0": "user_input"}},
		{"a rule cancelled", map[string]string{"bundled.yaml": inputRule + logRule, "r.yaml": "rules:\n- cancel: log_injection\n"},
			map[string]string{"a.Query/0": "user_input html_escaped"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.files["m.yaml"] = queryModel
			sameTable(t, c.files, c.want)
		})
	}
}

// A label that the user declares is a source like the bundled ones: a pair takes it if it picks it, by `any_except`, by
// its name or by a prefix, and a pair that lists bundled labels only does not.
func TestRuleTableOfAUsersLabel(t *testing.T) {
	const own = `labels: {value_from: [{name: a/queue.message, means: a message of the queue}]}
`
	const bundledOnly = `[{label: http.*}, {label: rpc.*}, {label: cli.*}, {label: archive.entry_name}, {label: vcs.*}, {label: validation.target}]`
	for _, c := range []struct {
		name, from string
		want       string // the labels found at the sink
	}{
		{"all but one", `{any_except: [file.content]}`, "user_input a/queue.message"},
		{"all", `{any_except: [store.read]}`, "user_input file_content a/queue.message json_escaped html_escaped&json_escaped"},
		{"by name", `[{label: a/queue.message}]`, "a/queue.message"},
		{"by prefix", `[{label: a/queue.*}, {label: file.content}]`, "file_content a/queue.message"},
		{"bundled only", bundledOnly, "user_input"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sameTable(t, map[string]string{"m.yaml": own + queryModel, "r.yaml": `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: ` + c.from + `, used_as: [{label: sql.statement}]}]
  not_reported_when_checked: [html.escaped]
`}, map[string]string{"a.Query/0": c.want})
		})
	}
}
