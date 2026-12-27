package modelfile

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"go.yaml.in/yaml/v4"
)

// RuleFile is one rule file.
type RuleFile struct {
	File    string
	Bundled bool
	Name    string // rule_set, of a bundled file
	Rules   []RuleEntry
}

// RuleEntry is one item of `rules`: *Rule, *ExtendRule or *CancelRule.
type RuleEntry interface{ line() int }

// Rule says which sources must not reach which uses.
type Rule struct {
	Line        int
	ID          string
	Pairs       []Pair
	NotReported []string // not_reported_when_checked
	AlsoReport  []string // also_report_when_checked
	Provenance
}

// Hiding are the checks that keep the rule from reporting, written and reserved.
func (r *Rule) Hiding() []Hiding { return HidingChecks(r.NotReported, r.AlsoReport) }

// ExtendRule adds to a rule of another file.
type ExtendRule struct {
	Line        int
	Target      string
	Pairs       []Pair
	ToPair      []Pair // Name is the pair that is added to
	NotReported []string
	AlsoReport  []string
	Provenance
}

// CancelRule takes a rule out.
type CancelRule struct {
	Line   int
	Target string
	Provenance
}

func (e *Rule) line() int       { return e.Line }
func (e *ExtendRule) line() int { return e.Line }
func (e *CancelRule) line() int { return e.Line }

// Pair is a set of sources and the uses that they must not reach.
type Pair struct {
	Line   int
	Name   string
	From   Selection
	UsedAs []RuleUse
}

// Selection picks source labels: those of Labels, or every one but those of AnyExcept. A name that ends in `*` is a
// prefix.
type Selection struct {
	Labels    []string
	AnyExcept []string
}

// RuleUse is one item of a pair's `used_as`: a label, or a place of a function.
type RuleUse struct {
	Label    string
	Function string
	At       *Position // of Function
}

func (r *reader) rules(o *object) *RuleFile {
	f := &RuleFile{File: r.file, Bundled: r.bundled}
	if v := r.sideKey(o, "rule_set", true); v != nil {
		f.Name, _ = r.str(v, "rule_set", kindFree)
	}
	if v := o.need("rules"); v != nil {
		for _, n := range r.list(v, "rules", true) {
			if e := r.rule(n); e != nil {
				f.Rules = append(f.Rules, e)
			}
		}
	}
	o.done()
	return f
}

func (r *reader) rule(n *yaml.Node) RuleEntry {
	o, ok := r.object(n, "a rule")
	if !ok {
		return nil
	}
	var kinds []string
	for _, k := range []string{"rule", "extend", "cancel"} {
		if _, ok := o.vals[k]; ok {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) != 1 {
		r.errorf(CodeMissingField, n, "give each item one of rule, extend or cancel", "an item of rules has %d of rule, extend and cancel", len(kinds))
		return nil
	}
	if r.userOnly(o, kinds[0]) {
		return nil
	}
	id, nn := o.needText(kinds[0], kindFree)
	if nn == nil {
		return nil
	}
	prov := r.provenance(o)
	var out RuleEntry
	switch kinds[0] {
	case "rule":
		rule := &Rule{Line: n.Line, ID: id, Provenance: prov}
		if v := o.need("pairs"); v != nil {
			rule.Pairs = r.pairs(v)
		}
		rule.NotReported = r.checks(o.get("not_reported_when_checked"), "not_reported_when_checked")
		rule.AlsoReport = r.alsoReport(o.get("also_report_when_checked"))
		r.hidesAndReports(n, "rule", id, rule.NotReported, rule.AlsoReport)
		out = rule
	case "extend":
		x := &ExtendRule{Line: n.Line, Target: id, Provenance: prov}
		if v := o.need("add"); v != nil {
			r.ruleAdd(v, x)
			r.hidesAndReports(n, "extend", id, x.NotReported, x.AlsoReport)
		}
		out = x
	case "cancel":
		out = &CancelRule{Line: n.Line, Target: id, Provenance: prov}
	}
	o.done()
	return out
}

// hidesAndReports refuses a check that one item puts in both lists: it says two opposite things.
func (r *reader) hidesAndReports(n *yaml.Node, kind, id string, notReported, alsoReport []string) {
	for _, c := range alsoReport {
		if slices.Contains(notReported, c) {
			r.errorf(CodeValue, n, "keep it in one of the two", "%s %q both hides and reports %q", kind, id, c)
		}
	}
}

func (r *reader) ruleAdd(v *yaml.Node, x *ExtendRule) {
	a, ok := r.object(v, "add")
	if !ok {
		return
	}
	if p := a.get("pairs"); p != nil {
		x.Pairs = r.pairs(p)
	}
	if t := a.get("to_pair"); t != nil {
		if to, ok := r.object(t, "to_pair"); ok {
			if len(to.keys) == 0 {
				r.errorf(CodeEmptyList, t, "name the pairs to add to", "`to_pair` names no pair")
			}
			for _, k := range to.keys {
				body := to.get(k.Value)
				b, ok := r.object(body, "an item of to_pair")
				if !ok {
					continue
				}
				pair := Pair{Line: k.Line, Name: k.Value}
				if f := b.get("value_from"); f != nil {
					pair.From = r.selection(f)
				}
				if u := b.get("used_as"); u != nil {
					pair.UsedAs = r.ruleUses(u)
				}
				b.done()
				if b.vals["value_from"] == nil && b.vals["used_as"] == nil {
					r.errorf(CodeEmptyList, body, "add value_from or used_as", "nothing is added to the pair %q", k.Value)
				}
				x.ToPair = append(x.ToPair, pair)
			}
		}
	}
	x.NotReported = r.checks(a.get("not_reported_when_checked"), "not_reported_when_checked")
	x.AlsoReport = r.alsoReport(a.get("also_report_when_checked"))
	a.done()
	if len(a.keys) == 0 {
		r.errorf(CodeEmptyList, v, "write what to add", "`add` adds nothing")
	}
}

func (r *reader) pairs(v *yaml.Node) []Pair {
	var out []Pair
	for _, n := range r.list(v, "pairs", true) {
		o, ok := r.object(n, "a pair")
		if !ok {
			continue
		}
		p := Pair{Line: n.Line}
		p.Name, _ = o.needText("pair", kindFree)
		from, uses := o.get("value_from"), o.get("used_as")
		if from == nil || uses == nil {
			r.errorf(CodeEmptyList, n, "give the pair both value_from and used_as", "the pair %q has no sources or no uses", p.Name)
		}
		if from != nil {
			p.From = r.selection(from)
		}
		if uses != nil {
			p.UsedAs = r.ruleUses(uses)
		}
		o.done()
		out = append(out, p)
	}
	return out
}

// selection reads `value_from` of a pair: a list of `{label: x}`, or `{any_except: [x]}`.
func (r *reader) selection(v *yaml.Node) Selection {
	var s Selection
	if v.Kind == yaml.MappingNode {
		if o, ok := r.object(v, "value_from"); ok {
			if x := o.need("any_except"); x != nil {
				for _, item := range r.list(x, "any_except", true) {
					if name, ok := r.str(item, "any_except", kindLabel); ok {
						r.ref(item, name, RoleSource, true)
						s.AnyExcept = append(s.AnyExcept, name)
					}
				}
			}
			o.done()
		}
		return s
	}
	for _, n := range r.list(v, "value_from", true) {
		if o, ok := r.object(n, "an item of value_from"); ok {
			s.Labels = append(s.Labels, r.labelAt(o, RoleSource, true))
			o.done()
		}
	}
	return s
}

func (r *reader) ruleUses(v *yaml.Node) []RuleUse {
	var out []RuleUse
	for _, n := range r.list(v, "used_as", true) {
		o, ok := r.object(n, "an item of used_as")
		if !ok {
			continue
		}
		var u RuleUse
		if _, byName := o.vals["function"]; byName {
			u.Function, _ = o.needText("function", kindSymbol)
			u.At = r.ruleUseAt(u.Function, o.need("at"))
		} else {
			u.Label = r.labelAt(o, RoleUse, true)
		}
		o.done()
		out = append(out, u)
	}
	return out
}

// ruleUseAt reads `at` of a use that names a function. A rule file has no language, so the name says that of the
// function (ir.LangOf), and `recv` is not read as arg0 as in a model file of Rust: on a function of Rust it is refused,
// since on a static call the analysis has no receiver apart from the arguments and it would find nothing there. It is
// refused as written, so that a shape that is no position in any language (`recv[0]`) says arg0 too.
func (r *reader) ruleUseAt(function string, at *yaml.Node) *Position {
	if ir.LangOf(ir.FuncID(function)) == ir.LangRust && writtenAtRecv(at) {
		r.errorf(CodePosition, at, "write arg0 in place of recv", "at %q: `self` of a function of Rust is arg0, not recv", at.Value)
		return nil
	}
	return r.position(at, "at", slotUseAt)
}

func (r *reader) checks(v *yaml.Node, key string) []string {
	var out []string
	for _, item := range r.list(v, key, true) {
		if name, ok := r.str(item, key, kindLabel); ok {
			r.ref(item, name, RoleCheck, false)
			out = append(out, name)
		}
	}
	return out
}

// alsoReport is checks for the reserved ones: only they hide without being written.
func (r *reader) alsoReport(v *yaml.Node) []string {
	out := r.checks(v, "also_report_when_checked")
	for _, c := range out {
		if !slices.Contains(Reserved(), c) {
			r.errorf(CodeValue, v, "write one of "+strings.Join(Reserved(), ", "), "%q does not hide by default, so there is nothing to report also", c)
		}
	}
	return out
}
