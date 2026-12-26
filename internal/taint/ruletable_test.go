package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

func TestRuleTableFinds(t *testing.T) {
	x, sql, none := []string{"xss"}, []string{"sql_injection"}, []string{}
	rules := model.Merge(&model.RuleSet{Sanitizers: []model.Sanitizer{
		{Symbol: "a", Drops: []string{"user_input"}, Adds: []string{"html_escaped"}, Neutralises: &x},
		{Symbol: "b", Drops: []string{"user_input"}, Adds: []string{"url_encoded"}, Neutralises: &none},
		{Symbol: "c", Drops: []string{"user_input"}}, // no neutralises: no derived label
		{Symbol: "d", Drops: []string{"user_input"}, Adds: []string{"sql_escaped"}, Neutralises: &sql},
	}})
	ui := []string{"user_input"}
	for _, c := range []struct {
		from  []string
		label string
		ids   []string
		want  bool
	}{
		{ui, "user_input", []string{"xss"}, true},
		{ui, "html_escaped", []string{"xss"}, false},
		{ui, "html_escaped", []string{"command_injection"}, true},
		{ui, "html_escaped", []string{"xss", "command_injection"}, true},
		{nil, "html_escaped", []string{"xss"}, false},
		{[]string{"other"}, "html_escaped", []string{"command_injection"}, false},
		{[]string{"html_escaped"}, "html_escaped", []string{"xss"}, true},
		{ui, "url_encoded", []string{"xss"}, true},
		{ui, "html_escaped", nil, true},
		{ui, "unknown", []string{"xss"}, false},
		{nil, "unknown", []string{"xss"}, true},
		// several checks on one value: each one stops the rules that it names
		{ui, "html_escaped&sql_escaped", []string{"xss", "sql_injection"}, false},
		{ui, "html_escaped&sql_escaped", []string{"xss", "command_injection"}, true},
		{ui, "html_escaped&url_encoded", []string{"xss"}, false},
		{ui, "html_escaped&unknown", []string{"command_injection"}, false},
	} {
		site := &sites.Site{ID: "s", Role: sites.RoleSink, Labels: c.from, Categories: c.ids}
		if len(c.ids) == 1 {
			site.Category, site.Categories = c.ids[0], nil
		}
		table := newRuleTable(rules, &sites.Result{Sites: []*sites.Site{site}})
		if got := table.finds("s", c.label); got != c.want {
			t.Errorf("from %v to %v: finds(%s) = %v, want %v", c.from, c.ids, c.label, got, c.want)
		}
	}
	// Nothing is known of a site that is not in the table, so nothing hides it: the label that the known site stops is a finding.
	known := &sites.Site{ID: "s", Role: sites.RoleSink, Labels: ui, Category: "xss"}
	table := newRuleTable(rules, &sites.Result{Sites: []*sites.Site{known}})
	for site, want := range map[string]bool{"s": false, "not_in_the_table": true} {
		if got := table.finds(site, "html_escaped"); got != want {
			t.Errorf("site %s: finds(html_escaped) = %v, want %v", site, got, want)
		}
	}
}
