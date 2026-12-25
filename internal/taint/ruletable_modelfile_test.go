package taint

import (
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
	for _, symbol := range []string{"a.Query", "a.Write", "a.Open", "a.Run"} {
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

// Rules written as the two kinds of files say what the same rules in one rule set say: the same arguments are uses, and
// the table finds the same labels there.
func TestRuleTableOfLayeredFiles(t *testing.T) {
	set, err := modelfile.Load([]modelfile.File{
		{Name: "m.yaml", Data: []byte(layeredModel)},
		{Name: "r.yaml", Data: []byte(layeredRules)},
	})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	lowered, err := layered.RuleSet("m.yaml")
	if err != nil {
		t.Fatal(err)
	}
	current, err := model.Parse(strings.NewReader(currentForm), "current.yaml")
	if err != nil {
		t.Fatal(err)
	}

	answers := func(rs *model.RuleSet) []string {
		rules := model.Merge(rs)
		found := useSites(rules)
		table := newRuleTable(rules, &sites.Result{Sites: found})
		var out []string
		for _, s := range found {
			for _, label := range []string{"user_input", "file_content", "html_escaped", "json_escaped", "html_escaped&json_escaped"} {
				out = append(out, s.ID+" "+label+" "+strconv.FormatBool(table.finds(s.ID, label)))
			}
		}
		return out
	}
	got, want := answers(lowered), answers(current)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slices.ContainsFunc(want, func(a string) bool { return strings.HasSuffix(a, "false") }) {
		t.Error("the case stops nothing")
	}
}
