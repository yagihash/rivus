package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// ruleTable says from which values to which uses a finding is made, and which checks stop it. It is made once, from the loaded
// rules and the sites, and is only read while the code is analysed.
type ruleTable struct {
	// uses is what the table says of each sink site, by site ID. Sites that the table says the same of share one entry.
	uses map[string]*sinkUse
	// checks are the labels that a sanitizer with neutralises gives to what it lets through (model.Rules.Derived).
	checks map[string]*model.DerivedLabel
}

// findingRule is what the table says of one rule id (the category of a finding). One id may take different origins to different
// uses: that is in the from of each use.
type findingRule struct {
	// notIf are the checks that stop the finding.
	notIf map[string]bool
}

// sinkUse is what the table says of one use: the origins it takes, and the rules it is a use of (none: no id is known).
type sinkUse struct {
	from  []string // none: every origin
	rules []*findingRule
}

func newRuleTable(rules *model.Rules, st *sites.Result) *ruleTable {
	t := &ruleTable{uses: map[string]*sinkUse{}}
	if rules != nil {
		t.checks = rules.Derived
	}
	byID := map[string]*findingRule{}
	rule := func(id string) *findingRule {
		r := byID[id]
		if r == nil {
			r = &findingRule{notIf: map[string]bool{}}
			byID[id] = r
		}
		return r
	}
	for check, d := range t.checks {
		for _, id := range d.Neutralises {
			rule(id).notIf[check] = true
		}
	}
	if st == nil {
		return t
	}
	same := map[string]*sinkUse{}
	for _, site := range st.Sites {
		if site.Role != sites.RoleSink {
			continue
		}
		ids := site.Categories
		if len(ids) == 0 && site.Category != "" {
			ids = []string{site.Category}
		}
		key := strings.Join(ids, "\x00") + "\x01" + strings.Join(site.Labels, "\x00")
		u := same[key]
		if u == nil {
			u = &sinkUse{from: site.Labels}
			for _, id := range ids {
				u.rules = append(u.rules, rule(id))
			}
			same[key] = u
		}
		t.uses[site.ID] = u
	}
	return t
}

// names says whether a rule of the use of the sink site stops at the check.
func (t *ruleTable) names(siteID, check string) bool {
	u := t.uses[listedSite(siteID)]
	return u != nil && slices.ContainsFunc(u.rules, func(r *findingRule) bool { return r.notIf[check] })
}

// finds says whether a value with the label, in the use of the sink site, is a finding. A label that the use names always is one.
// A label that a check was put on is one if the use takes one of the origins that the check was put on, and the checks of the label
// do not stop all the rules of the use.
func (t *ruleTable) finds(siteID, label string) bool {
	u := t.uses[listedSite(siteID)]
	if u == nil {
		return true // not a sink site of this run: nothing is known that would hide it
	}
	if slices.Contains(u.from, label) {
		return true
	}
	// a label is one check, or several joined by `&` (a value that went through several sanitizers)
	var one [1]string
	parts := one[:]
	if t.checks[label] != nil || !strings.Contains(label, "&") {
		one[0] = label
	} else {
		parts = strings.Split(label, "&")
	}
	taken := len(u.from) == 0
	for _, p := range parts {
		d := t.checks[p]
		if d == nil {
			return len(u.from) == 0 // no check: an origin, which the use takes only if it takes every one
		}
		taken = taken || slices.ContainsFunc(d.From, func(f string) bool { return slices.Contains(u.from, f) })
	}
	if !taken {
		return false
	}
	if len(u.rules) == 0 {
		return true
	}
	return slices.ContainsFunc(u.rules, func(r *findingRule) bool {
		return !slices.ContainsFunc(parts, func(p string) bool { return r.notIf[p] })
	})
}
