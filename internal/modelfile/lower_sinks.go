package modelfile

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// The uses of a row become sinks where a rule is about them: the id of the rule is the category, the sources of its pairs
// are what the sink accepts, and the checks that a rule names are what the sanitizers neutralise. A rule is about a use by
// the label of the use, or by naming the function and the place; a function so named that no row is about gets its sinks
// from the rule set of the rule file. A use is at an argument, a named argument, the variadic arguments, the receiver,
// or a part of an argument or of the receiver (lower_places.go). The conditions of a use are those of the sink (lower_conditions.go);
// uses with different conditions make sinks of their own (sinksOf).
//
// The analysis makes one site of the sinks of a call that are of one category, and one of the sinks of several categories
// that are at the same positions, and takes their sources together. So a rule has to take the same sources at every
// place of a function, and two rules that may be at the same positions have to take the same sources.
//
// The reserved checks are left to the analysis, which decides where they hide by itself (a fixed host only for the
// categories ssrf and open_redirect, whatever uses the rule is about).

// UnruledUse is a use of a row that no rule is about (ruled): it makes no sink.
type UnruledUse struct {
	ChangeTarget
	Ref       Ref
	Label, At string
}

// UnruledUses are the uses, of every row in use, that no rule is about.
func (l *Layered) UnruledUses() []UnruledUse {
	var out []UnruledUse
	seen := map[UnruledUse]bool{} // an `extend` of a name of a function and of a type is in both rows
	for _, row := range l.Rows {
		for _, s := range gather(row.Parts, usedAs) {
			if !l.ruled(row.Name, s.v) {
				u := UnruledUse{row.ChangeTarget, s.part.Ref, s.v.Label, s.v.At.Text}
				if !seen[u] {
					seen[u] = true
					out = append(out, u)
				}
			}
		}
	}
	return out
}

func usedAs(e Effects) []Use { return e.UsedAs }

// ruled says whether a rule is about a use of the function: by its label, or by naming the function and the place. What
// such a use says that no sink can is refused.
func (l *Layered) ruled(function string, u Use) bool {
	return len(l.rulesOf(u.Label)) > 0 || l.namesByRule(function, u.At)
}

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

// namedUse is a use that a pair of a rule names by its function.
type namedUse struct {
	by       ruledBy
	function string
	at       Position
	part     RowPart
}

// namedUses are the uses that the rules in use name by their function, by that function.
func (l *Layered) namedUses() map[string][]namedUse {
	out := map[string][]namedUse{}
	for _, r := range l.Rules {
		for i, p := range r.Pairs {
			for _, u := range p.UsedAs {
				if u.Function != "" {
					out[u.Function] = append(out[u.Function], namedUse{ruledBy{r, i}, u.Function, *u.At, p.said[canonical(u)]})
				}
			}
		}
	}
	return out
}

// namesByRule says whether a rule names the place of the function, by itself or with a place that takes it: `args` takes every
// argument, named argument and variadic argument with what is in them (not the receiver), and `varargs` takes `varargN`.
func (l *Layered) namesByRule(function string, at Position) bool {
	return slices.ContainsFunc(l.named[function], func(u namedUse) bool { return namesPlace(u.at, at) })
}

// namesPlace says whether naming the place `named` names the place `at`: the same one, or one that `named` takes.
func namesPlace(named, at Position) bool {
	every := named.Base == BaseArgs && len(named.Steps) == 0 && (at.Base == BaseArg || at.Base == BaseNamed || at.Base == BaseVarargs)
	variadic := named.Base == BaseVarargs && named.Index < 0 && len(named.Steps) == 0 && at.Base == BaseVarargs && len(at.Steps) == 0
	same := named.Base == at.Base && named.Index == at.Index && named.Name == at.Name && slices.Equal(named.Steps, at.Steps)
	return every || variadic || same
}

// namedAmong says whether a rule names a place of the function that takes the place `at` or that `at` takes.
func (l *Layered) namedAmong(function string, at Position) bool {
	return slices.ContainsFunc(l.named[function], func(u namedUse) bool {
		return namesPlace(u.at, at) || namesPlace(at, u.at)
	})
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
	var named []string // by a selection
	for _, s := range p.From {
		named = append(named, s.Labels...)
	}
	labels := lw.l.sourceLabels()
	picked, missed := map[string]string{}, map[string]string{} // current name: a label of it
	for _, label := range labels {
		name, ok := currentName(RoleSource, label.Name)
		switch {
		case !ok:
			// no row gives it as an origin: its lowering is refused, or it only marks a call (store.read, lower_store.go)
			// `*` says every source, as any_except does; a longer prefix names the label
			if slices.ContainsFunc(named, func(n string) bool { return n != "*" && labelMatches(n, label.Name) }) {
				return no("%s has no name in the analysis", label.Name)
			}
		case picks(p.From, label.Name):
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
	case len(missed) == 0:
		return accepted{ok: true}
	}
	return accepted{sortedSet(out), true}
}

// sourceLabels are every label that a source can give: the bundled ones and those that the model files declare.
func (l *Layered) sourceLabels() []Label {
	labels := slices.Clone(vocabulary[RoleSource])
	for _, m := range l.models {
		labels = append(labels, m.Labels[RoleSource]...)
	}
	return labels
}

// picks says whether one of the selections takes the source label.
func picks(from []Selection, label string) bool {
	matches := func(names []string) bool {
		return slices.ContainsFunc(names, func(n string) bool { return labelMatches(n, label) })
	}
	return slices.ContainsFunc(from, func(s Selection) bool {
		return matches(s.Labels) || len(s.AnyExcept) > 0 && !matches(s.AnyExcept)
	})
}

// ruledAt is a use of a function that a pair of a rule is about.
type ruledAt struct {
	by   ruledBy
	at   Position
	part RowPart // that says the use of the function, or names it
	rule RowPart // of the rule file: that says the use of the pair, or what the pair takes
	when conditions
	// ofRow says that a row of the function says the use (model.Sink.OfRow), not a rule that names the function
	ofRow bool
	// onReturn is Use.OnReturn
	onReturn bool
}

// ruled is the use of a function that a rule names.
func (u namedUse) ruled() ruledAt {
	pair := u.by.rule.Pairs[u.by.pair]
	return ruledAt{by: u.by, at: u.at, part: u.part, rule: preferUser(pair.sourced, u.part)}
}

// said is the part of the rule files that makes a use with the label one of the pair's: a user's, where one added the
// use or a source of the pair.
func (b ruledBy) said(label string) RowPart {
	pair := b.rule.Pairs[b.pair]
	out := pair.sourced
	for _, u := range pair.UsedAs {
		if u.Function == "" && labelMatches(u.Label, label) {
			out = preferUser(out, pair.said[canonical(u)])
		}
	}
	return out
}

// sinks are the uses of a row that a rule is about, by its label or, where named is set, by naming the function.
func (lw *lowering) sinks(row *Row, named bool) {
	var uses []ruledAt
	for _, s := range gather(row.Parts, usedAs) {
		// a rule that names the function has no conditions, so it would take those of the use away
		if len(s.v.OnlyWhen)+len(s.v.NotWhen) > 0 && lw.l.namedAmong(row.Name, s.v.At) {
			lw.no(s.part.Ref, "used_as", "a use with conditions cannot be at a place that a rule names by the function")
			continue
		}
		if !lw.l.ruled(row.Name, s.v) {
			continue // UnruledUses lists it
		}
		lw.onlyKnown(s.part.Ref, s.v, "Label", "At", "OnlyWhen", "NotWhen", "OnReturn")
		when, ok := lw.conditionsOf(s.part.Ref, s.v)
		if !ok {
			continue
		}
		for _, b := range lw.l.rulesOf(s.v.Label) {
			uses = append(uses, ruledAt{by: b, at: s.v.At, part: s.part, rule: b.said(s.v.Label), when: when, ofRow: true, onReturn: s.v.OnReturn})
		}
	}
	if named {
		for _, u := range lw.l.named[row.Name] {
			if u.asks(row.Alone) {
				uses = append(uses, u.ruled())
			}
		}
	}
	if row.Kind == RowType {
		for _, u := range uses {
			lw.no(u.part.Ref, "used_as", "a type is not a use")
		}
		return
	}
	for _, s := range lw.sinksOf(row.Name, uses) {
		lw.rs.Sinks = append(lw.rs.Sinks, s.Sink)
	}
}

// asks says whether a use that a rule names asks for a sink, where rowsOut says that the rows of the function are out:
// a bundled use is about those rows, a user's asks all the same.
func (u namedUse) asks(rowsOut bool) bool { return !rowsOut || !u.part.File.Bundled }

// namedSinks are the sinks of the functions that rules name and no row is about. They are made from the uses of every
// rule file, since the sources are taken together. All the sinks of a function are in the set of one file, so that
// model.Merge keeps their order: the file of its first use, a user's before a bundled one.
func (lw *lowering) namedSinks(file FileID) {
	rows := map[string]bool{}
	for _, row := range lw.l.Rows {
		if row.Kind < RowField { // a field row and a marker row make no sinks
			rows[row.Name] = true
		}
	}
	uses := map[string][]ruledAt{}
	for function, of := range lw.l.named {
		if rows[function] {
			continue
		}
		if lw.l.options.Partial && !slices.ContainsFunc(of, func(u namedUse) bool { return !u.part.File.Bundled }) {
			continue
		}
		for _, u := range of {
			if _, out := lw.l.outRows[function]; u.asks(out) {
				uses[function] = append(uses[function], u.ruled())
			}
		}
	}
	for _, function := range slices.Sorted(maps.Keys(uses)) {
		of := uses[function]
		home := of[max(0, slices.IndexFunc(of, func(u ruledAt) bool { return !u.part.File.Bundled }))].part
		from := lw.count()
		for _, s := range lw.sinksOf(function, of) {
			if home.Ref.File != file {
				continue
			}
			lw.rs.Sinks = append(lw.rs.Sinks, s.Sink)
		}
		lw.judgeNames(from, RowFunction, function, home.Ref)
	}
}

// useGroup are the uses of one rule at a function that have the same conditions: one sink.
type useGroup struct {
	at    map[sinkPlace]accepted // the sources at each place that a use is at
	from  RowPart                // whose rationale the sink has, and where its errors are
	rule  RowPart                // whose file the sink is of
	when  conditions             // of every use
	ofRow bool                   // a use of a row of the function is among them
}

// otherType refuses two uses of a rule whose argument_type_is differ. The error is at the user's of the two.
func (lw *lowering) otherType(function, rule string, first, second RowPart) {
	here, there := second, first
	if here.File.Bundled && !there.File.Bundled {
		here, there = first, second
	}
	what := fmt.Sprintf("used_as: rule %q has different argument_type_is conditions at two uses of %s", rule, function)
	if here.Ref != there.Ref {
		what += fmt.Sprintf(": this one and the one at %s:%d", there.File.Name, there.Line)
	}
	lw.refuse(Error{CodeNoCurrentForm, here.File.Name, here.Line, what,
		fmt.Sprintf("`cancel` %s and write its row whole, with the same argument_type_is on all its uses of the rule (a rule that names %s has none)", function, function)})
}

type madeSink struct {
	model.Sink
	from RowPart // whose rationale it has, and where its errors are
}

// sinksOf makes the sinks of each rule that the uses of a function are of: one for each set of facts that the uses have
// (`not_when`, and `only_when` but for argument_type_is). The sinks of a rule at a call are one site, and a use holds
// where its sink is not taken away, so uses with different facts stand together: any one of them is enough.
func (lw *lowering) sinksOf(function string, uses []ruledAt) []madeSink {
	// the uses at a return are a sink apart from those of an assignment
	type ruleID struct {
		id       string
		onReturn bool
	}
	var ids []ruleID
	byID := map[ruleID][]*useGroup{}
	if lw.l.options.NoBundledSourcesSinks {
		// a use stays where the user says it, or the rule's side of it: the place of a bundled one is not added to a sink
		uses = slices.DeleteFunc(slices.Clone(uses), func(u ruledAt) bool { return u.part.File.Bundled && u.rule.File.Bundled })
	}
	for _, u := range uses {
		at, why := placeOf(u.at)
		at.onReturn = u.onReturn
		if why != "" {
			lw.no(u.part.Ref, "used_as.at", why)
			continue
		}
		a := lw.accepts(u.by)
		if !a.ok {
			continue
		}
		id := ruleID{u.by.rule.ID, u.onReturn}
		groups, ok := byID[id]
		if !ok {
			ids = append(ids, id)
		}
		// the analysis reads the type condition of a site from one of its sinks, so all the sinks of a rule have the same
		if ok && !reflect.DeepEqual(groups[0].when.argType, u.when.argType) {
			lw.otherType(function, id.id, groups[0].from, u.part)
			continue
		}
		i := slices.IndexFunc(groups, func(g *useGroup) bool { return reflect.DeepEqual(g.when, u.when) })
		if i < 0 {
			i = len(groups)
			groups = append(groups, &useGroup{at: map[sinkPlace]accepted{}, from: u.part, when: u.when})
			byID[id] = groups
		}
		g := groups[i]
		g.from, g.rule = preferUser(g.from, u.part), preferUser(g.rule, u.rule)
		g.ofRow = g.ofRow || u.ofRow
		if old, ok := g.at[at]; ok {
			a = lw.together(old, a)
		}
		g.at[at] = a
	}
	var out []madeSink
	for _, id := range ids {
		var taken []string // the sources of the first sink of the rule
		for i, x := range byID[id] {
			places := slices.SortedFunc(maps.Keys(x.at), comparePlaces)
			all, atEvery := x.at[sinkPlace{base: BaseArgs, index: -1, onReturn: id.onReturn}]
			if !atEvery {
				all = x.at[places[0]]
			}
			if i == 0 {
				taken = all.labels
			}
			if !slices.Equal(taken, all.labels) {
				lw.no(x.from.Ref, "used_as", fmt.Sprintf("rule %q takes different sources at two uses of %s that have different conditions", id.id, function))
				break
			}
			refuse := false
			for _, p := range places {
				// every argument takes the sources of `args` and its own; else each place takes the same ones. The receiver is
				// no argument: `args` gives it nothing.
				of := x.at[p]
				if atEvery && p.base != BaseRecv {
					of = lw.together(all, of)
				}
				refuse = refuse || !slices.Equal(of.labels, all.labels)
			}
			if refuse {
				lw.no(x.from.Ref, "used_as", fmt.Sprintf("rule %q takes different sources at two places of one function", id.id))
				break
			}
			s, why := sinkAt(places)
			if why != "" {
				lw.no(x.from.Ref, "used_as.at", why)
				continue
			}
			s.Provenance, s.Symbol, s.Category, s.Accepts = lw.origin(x.from), function, id.id, all.labels
			if s.OnReturn {
				s.Where = fmt.Sprintf("%s:%d", x.from.File.Name, x.from.Line)
			}
			s.Origin, s.OfRow = lw.origin(x.rule).Origin, x.ofRow
			// from is a user's where any use is
			s.UsersUse = s.Origin == model.OriginBuiltin && !x.from.File.Bundled
			x.when.set(&s)
			out = append(out, madeSink{s, x.from})
		}
	}
	// Of the categories at the same positions, the first one names the finding and decides whether it has the note of
	// an escaping function, so a category that has the note goes first.
	rank := func(s madeSink) int {
		if model.HasEscapeCaveat(s.Category) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(a, b madeSink) int { return cmp.Compare(rank(a), rank(b)) })
	for i, x := range out {
		for _, o := range out[:i] {
			if !x.FieldWrite && !x.OnReturn && !o.OnReturn && mayReadTheSame(o.Sink, x.Sink, o.from.File.Bundled && x.from.File.Bundled) && !slices.Equal(o.Accepts, x.Accepts) {
				lw.no(x.from.Ref, "used_as", fmt.Sprintf("rules %q and %q take different sources at the same places of one function (or at a named argument of a user's row, which may be any place), and the analysis cannot keep them apart yet", o.Category, x.Category))
				break
			}
		}
	}
	return out
}

// together are the sources of a and of b. When they are every source there is, that is every value, as of a pair that
// picks all of them.
func (lw *lowering) together(a, b accepted) accepted {
	every := accepted{ok: true}
	if a.labels == nil || b.labels == nil {
		return every
	}
	labels := sortedSet(slices.Concat(a.labels, b.labels))
	if slices.Equal(labels, lw.everyOrigin()) {
		return every
	}
	return accepted{labels, true}
}

// neutralise writes on each sanitizer the rules that name its check.
func (lw *lowering) neutralise(san *model.Sanitizer, at Ref, key string) {
	var ids []string
	for i, check := range san.Adds {
		var of []string
		for _, r := range lw.l.Rules {
			if slices.ContainsFunc(r.Hiding(), func(h Hiding) bool {
				name, ok := hidingName(h.Check)
				return h.Written && ok && name == check
			}) {
				of = append(of, r.ID)
			}
		}
		if i > 0 && !slices.Equal(ids, of) {
			lw.no(at, key, "two checks on one move or one source are named by different rules")
			return
		}
		ids = of
	}
	*san.Neutralises = append(*san.Neutralises, ids...)
}
