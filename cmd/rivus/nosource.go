package main

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// What a `value_from: none` of a function takes away is asked of rules of their own: every shipped row and pack as it is
// written, whatever the flags leave out, with the user's files without their `none`s, the sources alone. A source that these have for the
// function is one that the row takes away, or that a flag had left nothing of for it to take.

// judgedNone: the rule is a `none` that is asked about: not one of a row with match:, which stands for implementations.
func judgedNone(s model.Source) bool { return s.Match == "" && s.SaysNone() }

// noneRows are the functions that the user's files say `value_from: none` of, by the name the row writes and its file.
func noneRows(sets []*model.RuleSet, user func(*model.RuleSet) bool) [][2]string {
	var out [][2]string
	for _, rs := range sets {
		if !user(rs) {
			continue
		}
		for _, set := range []*model.RuleSet{rs, rs.ByExtends} {
			if set == nil {
				continue
			}
			for _, s := range set.Sources {
				if k := [2]string{s.Symbol, rs.Origin}; judgedNone(s) && !slices.Contains(out, k) {
					out = append(out, k)
				}
			}
		}
	}
	return out
}

// sourcesWithoutNone are those rules, not yet fitted to the program; nil where no file of the user's says `none` of a function.
func sourcesWithoutNone(sets []*model.RuleSet, user func(*model.RuleSet) bool) (*model.Rules, error) {
	if len(noneRows(sets, user)) == 0 {
		return nil, nil
	}
	all, err := loadShippedPacks(builtin.All)
	if err != nil {
		return nil, err
	}
	refs := make([]string, len(all))
	for i, p := range all {
		refs[i] = p.Ref()
	}
	shipped, err := layerer{}.layer(nil, all, refs)
	if err != nil {
		return nil, err
	}
	// the sources alone: with the rows that the user's replace beside them, the other roles could disagree, and Fit refuses that
	var out []*model.RuleSet
	add := func(rs *model.RuleSet, keep func(model.Source) bool) {
		c := &model.RuleSet{Name: rs.Name, Origin: rs.Origin, SelfFirst: rs.SelfFirst}
		for _, s := range rs.Sources {
			if keep(s) {
				c.Sources = append(c.Sources, s)
			}
		}
		out = append(out, c)
	}
	for _, rs := range slices.Concat(shipped.standard, shipped.packSets(refs)) {
		add(rs, func(model.Source) bool { return true })
	}
	for _, rs := range sets {
		// the shipped sets and the packs are there already
		if user(rs) {
			add(rs, func(s model.Source) bool { return !judgedNone(s) })
		}
	}
	return model.Merge(out...), nil
}

// noSourceRows lists the rows of the user that say `value_from: none` of a function of the program and take no source
// away: no rule of without (sourcesWithoutNone, fitted) makes a source of what a call of the function gives, and none
// makes one of an argument that a function of the project receives. A source at the receiver of a type or marker row is
// not counted: what the method returns of its receiver is followed with or without it.
func noSourceRows(src ir.Source, rows [][2]string, without *model.Rules, names progNames) []report.UnmatchedRule {
	if without == nil {
		return nil
	}
	canon := src.Header().CanonType()
	var out []report.UnmatchedRule
	for _, r := range rows {
		symbol, file := r[0], r[1]
		written := []string{symbol, canon.CanonPath(symbol)}
		named := func(sym string) bool {
			return slices.ContainsFunc(symbolNames(sym), func(s string) bool {
				return slices.ContainsFunc(written, func(w string) bool { return w == s || model.MatchMajor(w, s) })
			})
		}
		met, taken := false, false
		for sym := range names.syms {
			if !named(sym) {
				continue
			}
			met = true
			taken = taken || len(without.CallSources[sym]) > 0 || len(without.CallbackParams[sym]) > 0
		}
		// a `none` row is a parameter source, which a wrapper of the project is met by with no call (progNames.wrappers)
		for sym := range names.wrappers {
			met = met || named(sym)
		}
		if met && !taken && !receivesSource(src, without, named) {
			out = append(out, report.UnmatchedRule{Role: sites.RoleSource, Symbol: symbol, File: file, NoSource: true})
		}
	}
	return out
}

// receivesSource reports whether a function of the project that named takes receives a source at one of its arguments.
func receivesSource(src ir.Source, rules *model.Rules, named func(string) bool) bool {
	canon := src.Header().CanonType()
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone || h.Dep || h.Symbol == "" || ir.IsMethodWrapper(h.ID) || !named(h.Symbol) {
			continue
		}
		fn := ir.Must(src, ir.Ref{ID: h.ID, Seq: i})
		if slices.ContainsFunc(sites.ParamSources(fn, rules, canon), func(p int) bool { return p > 0 || !fn.Recv }) {
			return true
		}
	}
	return false
}
