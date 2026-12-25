package modelfile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// The uses of a row become sinks where a rule is about them: the id of the rule is the category, the sources of its pair
// are what the sink accepts, and the checks that a rule names are what the sanitizers neutralise. Only one rule and one
// pair for a use, at a plain argument, can be said so far, and two rules cannot be about the same arguments of one
// function.
//
// The reserved checks are left to the analysis, which decides where they hide by itself (a fixed host only for the
// categories ssrf and open_redirect, whatever uses the rule is about).

// UnruledUse is a use of a row that no rule is about: it makes no sink.
type UnruledUse struct {
	ChangeTarget
	Ref       Ref
	Label, At string
}

// UnruledUses are the uses, of every row in use, that no rule is about.
func (l *Layered) UnruledUses() []UnruledUse {
	var out []UnruledUse
	for _, row := range l.Rows {
		for _, s := range gather(row.Parts, usedAs) {
			if len(l.rulesOf(s.v.Label)) == 0 {
				out = append(out, UnruledUse{row.ChangeTarget, s.part.Ref, s.v.Label, s.v.At.Text})
			}
		}
	}
	return out
}

func usedAs(e Effects) []Use { return e.UsedAs }

// ruledBy is a pair of a rule.
type ruledBy struct {
	rule *LayeredRule
	pair int
}

// rulesOf are the pairs that name the label of a use.
func (l *Layered) rulesOf(label string) []ruledBy {
	var out []ruledBy
	for _, r := range l.Rules {
		for i, p := range r.Pairs {
			if slices.ContainsFunc(p.UsedAs, func(u RuleUse) bool { return u.Function == "" && labelMatches(u.Label, label) }) {
				out = append(out, ruledBy{r, i})
			}
		}
	}
	return out
}

// labelMatches says whether a name of a rule, which may end in `*`, stands for the label.
func labelMatches(name, label string) bool {
	if stem, ok := strings.CutSuffix(name, "*"); ok {
		return strings.HasPrefix(label, stem)
	}
	return name == label
}

// refuseRules refuses what a rule says and no sink or sanitizer can. It looks at every rule, whatever the model file is
// about.
func (lw *lowering) refuseRules() {
	for _, r := range lw.l.Rules {
		if len(r.AlsoReport) > 0 {
			lw.no(r.From[0], "also_report_when_checked", fmt.Sprintf("rule %q: the analysis cannot report past a reserved check yet", r.ID))
		}
		for _, p := range r.Pairs {
			for _, u := range p.UsedAs {
				if u.Function != "" {
					lw.no(r.From[0], "used_as.function", fmt.Sprintf("rule %q: a use that a rule names by its function cannot be made yet", r.ID))
				}
			}
		}
		for _, c := range r.NotReported {
			if strings.Contains(c, "/") {
				lw.no(r.From[0], "not_reported_when_checked", fmt.Sprintf("rule %q: a user's check (%s) cannot be named by a rule yet", r.ID, c))
			}
		}
	}
}

type accepted struct {
	labels []string // nil: every value
	ok     bool
}

// accepts are the names that the analysis has for the sources of a pair.
func (lw *lowering) accepts(by ruledBy) accepted {
	if a, ok := lw.pairs[by]; ok {
		return a
	}
	a := lw.sourcesOf(by.rule, by.rule.Pairs[by.pair])
	if lw.pairs == nil {
		lw.pairs = map[ruledBy]accepted{}
	}
	lw.pairs[by] = a
	return a
}

func (lw *lowering) sourcesOf(r *LayeredRule, p LayeredPair) accepted {
	no := func(format string, args ...any) accepted {
		lw.no(r.From[0], "value_from", fmt.Sprintf("rule %q, pair %q: ", r.ID, p.Name)+fmt.Sprintf(format, args...))
		return accepted{}
	}
	matches := func(names []string, label string) bool {
		return slices.ContainsFunc(names, func(n string) bool { return labelMatches(n, label) })
	}
	picks := func(label string) bool {
		return slices.ContainsFunc(p.From, func(s Selection) bool {
			return matches(s.Labels, label) || len(s.AnyExcept) > 0 && !matches(s.AnyExcept, label)
		})
	}
	var named []string // by a selection, without a prefix
	for _, s := range p.From {
		for _, n := range s.Labels {
			if strings.Contains(n, "/") {
				return no("a user's source (%s) cannot be named by a rule yet", n)
			}
			named = append(named, n)
		}
	}
	users := false
	for _, m := range lw.l.models {
		for _, label := range m.Labels[RoleSource] {
			users = true
			if picks(label.Name) {
				return no("a user's source (%s) cannot be named by a rule yet", label.Name)
			}
		}
	}
	picked, missed := map[string]string{}, map[string]string{} // current name: a label of it
	for _, label := range vocabulary[RoleSource] {
		name, ok := currentName(RoleSource, label.Name)
		switch {
		case !ok:
			// no row can give it: its lowering is refused
			if slices.Contains(named, label.Name) {
				return no("%s has no name in the analysis", label.Name)
			}
		case picks(label.Name):
			picked[name] = label.Name
		default:
			missed[name] = label.Name
		}
	}
	var out []string
	for name, label := range picked {
		if other, ok := missed[name]; ok {
			return no("the analysis cannot tell %s from %s, so a rule about the one would be about the other too", label, other)
		}
		out = append(out, name)
	}
	switch {
	case len(out) == 0:
		return no("no source that the analysis has is picked")
	case len(missed) == 0 && !users:
		return accepted{ok: true}
	}
	return accepted{sortedSet(out), true}
}

// sinks are the used_as of a row that a rule is about: one sink for each rule.
func (lw *lowering) sinks(row *Row) {
	type sink struct {
		model.Sink
		every bool
		at    Ref // the first use, where an error about the whole sink is
	}
	var order []*sink
	byID := map[string]*sink{}
	for _, s := range gather(row.Parts, usedAs) {
		by := lw.l.rulesOf(s.v.Label)
		if len(by) == 0 {
			continue // UnruledUses lists it
		}
		if len(by) > 1 {
			lw.no(s.part.Ref, "used_as", fmt.Sprintf("%s is a use of more than one rule or pair", s.v.Label))
			continue
		}
		if row.Type {
			lw.no(s.part.Ref, "used_as", "a type is not a use")
			continue
		}
		lw.onlyKnown(s.part.Ref, s.v, "Label", "At")
		at := s.v.At
		if at.Base != BaseArg && at.Base != BaseArgs || len(at.Steps) > 0 {
			lw.no(s.part.Ref, "used_as.at", "a use is at one argument (argN) or at all of them (args)")
			continue
		}
		a := lw.accepts(by[0])
		if !a.ok {
			continue
		}
		id := by[0].rule.ID
		x := byID[id]
		if x == nil {
			x = &sink{Sink: model.Sink{Provenance: lw.origin(s.part), Symbol: row.Name, Category: id, Accepts: a.labels}, at: s.part.Ref}
			byID[id] = x
			order = append(order, x)
		} else if !slices.Equal(x.Accepts, a.labels) {
			// the analysis takes the sources of one category of a call together
			lw.no(s.part.Ref, "used_as", fmt.Sprintf("rule %q takes different sources at two places of one function", id))
			continue
		}
		if at.Base == BaseArgs {
			x.every = true
		} else if !slices.Contains(x.Args, at.Index) {
			x.Args = append(x.Args, at.Index)
		}
	}
	for i, x := range order {
		if x.every {
			x.Args = nil
		}
		slices.Sort(x.Args)
		// the analysis makes one site of the sinks of a call that are at the same arguments, and reports the sources of
		// each under the category of the first
		for _, o := range order[:i] {
			if slices.Equal(o.Args, x.Args) {
				lw.no(x.at, "used_as", fmt.Sprintf("rules %q and %q are about the same arguments of one function, and the analysis cannot keep them apart yet", o.Category, x.Category))
				break
			}
		}
		lw.rs.Sinks = append(lw.rs.Sinks, x.Sink)
	}
}

// neutralise writes on each sanitizer the rules that name its check.
func (lw *lowering) neutralise(san *model.Sanitizer, at Ref) {
	var ids []string
	for i, check := range san.Adds {
		var of []string
		for _, r := range lw.l.Rules {
			if slices.ContainsFunc(r.Hiding(), func(h Hiding) bool {
				name, ok := currentName(RoleCheck, h.Check)
				return h.Written && ok && name == check
			}) {
				of = append(of, r.ID)
			}
		}
		if i > 0 && !slices.Equal(ids, of) {
			lw.no(at, "adds_check", "two checks on one move are named by different rules")
			return
		}
		ids = of
	}
	*san.Neutralises = append(*san.Neutralises, ids...)
}
