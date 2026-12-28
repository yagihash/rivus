package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// addSource puts on dst, a value of type typ, what the source site gives: the element of each of its labels, and where
// the rules say that the value is checked from the start, what a sanitizer with that check would make of it. rules are
// those of the site that make this value a source (site.Src, or of an argument that the call fills, those that name
// it): what a rule says of another value takes no check away. Every place where a source gives a value goes through
// here.
func (s *state) addSource(dst Loc, site *sites.Site, rules []model.Source, typ ir.TypeID, w *why) {
	for _, label := range site.Labels {
		e := s.sourceElem(label, site.ID, typ)
		values, checked := s.checkedSource(e, rules, label)
		for _, x := range values {
			s.add(dst, x, w)
		}
		if checked {
			s.addUnchecked(dst, site, rules, label, e.path, w)
		}
	}
}

// checkedSource is what a source gives for the element e of a label: e itself, or, where the rules say that the value is
// checked from the start (checked), what a sanitizer with that check would make of it.
func (s *state) checkedSource(e Elem, rules []model.Source, label string) (values []Elem, checked bool) {
	check, ok := model.SharedCheck(rules, label)
	if !ok {
		return []Elem{e}, false
	}
	for _, x := range sanitize([]Elem{e}, opOf(check), s.eng.rules) {
		// the check leaves the value the same whole value, unlike a call of a sanitizer: the fields that
		// have their own row stay what the row says
		x.path = e.path
		values = append(values, x)
	}
	return values, true
}

// filling are the rules of srcs that fill the argument v of the call.
func filling(srcs []model.Source, cc *callCtx, v *sg.Value) []model.Source {
	var out []model.Source
	for _, src := range srcs {
		args := cc.argsAs(src.SelfFirst)
		if slices.ContainsFunc(src.Out, func(i int) bool { return i < len(args) && args[i] == v }) {
			out = append(out, src)
		}
	}
	return out
}
