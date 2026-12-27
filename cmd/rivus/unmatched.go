package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// unmatchedShown is how many unmatched rules the stderr line spells out; summary.unmatched_rules has all of them.
const unmatchedShown = 10

const roleSanitizer = "sanitizer"

// unmatchedRules lists the source, sink and sanitizer rules of the rule files that the user gave (-rules, the project's own) that the
// program does not meet: no function of it, call in it or type of a parameter or a local has the name the rule writes. Such a rule
// finds nothing, and nothing else says so: a name that is spelled as a library shows it (the public path of a Dart library that
// exports it, say) and the program names it where it is defined. What an `extend` of the user's adds to a row is asked too, whichever
// file has the row (model.RuleSet.ByExtends). The built-in rules are not asked: most of them have nothing to meet.
// A rule that does not name a function or a type (a field, a marker, extends) is not judged, and neither is one with `match:`
// (implementations): the functions it stands for are the ones that the rules expand it to, not the name it writes. A `/v*` in a name
// stands for a major of a Go module (`/v2` and up; none is not one).
// The names are read through the aliases of the program, as the rules are (model.Rules.Fit). replaced are the names in
// the bodies of the project that were left out: a row that has only those to meet is marked as such.
func unmatchedRules(src ir.Source, sets []*model.RuleSet, user func(*model.RuleSet) bool, replaced progNames) []report.UnmatchedRule {
	type row struct {
		role, kind, symbol, typ, file string
	}
	var rows []row
	add := func(rs *model.RuleSet, file string) {
		for _, s := range rs.Sources {
			switch s.Kind {
			case model.KindParamType:
				if s.Type != "" {
					rows = append(rows, row{sites.RoleSource, s.Kind, "", s.Type, file})
				}
			case model.KindCallResult, model.KindParam, model.KindCallbackParam:
				if s.Symbol != "" && s.Match == "" {
					rows = append(rows, row{sites.RoleSource, s.Kind, s.Symbol, "", file})
				}
			}
		}
		for _, s := range rs.Sinks {
			if s.Symbol != "" && s.Match == "" {
				rows = append(rows, row{sites.RoleSink, "", s.Symbol, "", file})
			}
		}
		for _, s := range rs.Sanitizers {
			if s.Symbol != "" && s.Match == "" {
				rows = append(rows, row{roleSanitizer, "", s.Symbol, "", file})
			}
		}
	}
	for _, rs := range sets {
		if !user(rs) {
			continue
		}
		add(rs, rs.Origin)
		if rs.ByExtends != nil {
			add(rs.ByExtends, rs.Origin)
		}
	}
	if len(rows) == 0 || src == nil {
		return nil
	}
	names := programNames(src, nil)
	canon := src.Header().CanonType()
	var out []report.UnmatchedRule
	seen := map[row]bool{}
	for _, r := range rows {
		if seen[r] {
			continue
		}
		seen[r] = true
		met := func(n progNames) bool {
			if r.typ != "" {
				return n.hasType(r.typ) || n.hasType(canon.Canon(r.typ))
			}
			return n.hasSymbol(r.symbol) || n.hasSymbol(canon.CanonPath(r.symbol))
		}
		if met(names) {
			continue
		}
		out = append(out, report.UnmatchedRule{Role: r.role, Kind: r.kind, Symbol: r.symbol, Type: r.typ, File: r.file, OnlyInReplacedBodies: met(replaced)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.Symbol+a.Type < b.Symbol+b.Type
	})
	return out
}

// progNames are what a program calls, defines and holds in the types of its parameters and locals.
type progNames struct {
	syms  map[string]bool
	types map[string]bool
}

// With keep, only the functions that it takes are read, and not the types that the program lists apart from them.
func programNames(src ir.Source, keep func(ir.Head) bool) progNames {
	n := progNames{syms: map[string]bool{}, types: map[string]bool{}}
	addType := func(t ir.TypeID) {
		for _, tok := range typeTokens(string(t)) {
			n.types[tok] = true
		}
	}
	for i, l := 0, src.Len(); i < l; i++ {
		h := src.Head(i)
		if h.Gone || keep != nil && !keep(h) {
			continue
		}
		ref := ir.Ref{ID: h.ID, Seq: i}
		f := ir.Must(src, ref)
		if f.Symbol != "" {
			n.addSymbol(f.Symbol)
		}
		n.syms[string(f.ID)] = true
		for _, p := range f.Params {
			addType(p.Type)
		}
		for _, lo := range f.Locals {
			addType(lo.Type)
		}
		for bi := range f.Blocks {
			for ii := range f.Blocks[bi].Instrs {
				in := &f.Blocks[bi].Instrs[ii]
				if in.Op == ir.OpCall && in.Callee != nil {
					if in.Callee.Symbol != "" {
						n.addSymbol(in.Callee.Symbol)
					}
					if in.Callee.Func != "" {
						n.syms[string(in.Callee.Func)] = true
					}
				}
			}
		}
	}
	if keep == nil {
		for _, t := range src.Header().Types {
			addType(t.ID)
		}
	}
	return n
}

// addSymbol adds a symbol, and for a method of an instance of a generic Go type or interface the name without the type
// arguments, which a row names every instance by.
func (n progNames) addSymbol(sym string) {
	n.syms[sym] = true
	if strings.HasPrefix(sym, "(") {
		n.syms[model.StripTypeArgs(sym)] = true
	}
}

// hasSymbol: the program has a function or a call of this name; a `/v*` of the name is a major of the module.
func (n progNames) hasSymbol(sym string) bool {
	if !strings.Contains(sym, model.MajorWildcard) {
		return n.syms[sym]
	}
	return anyMatches(sym, n.syms)
}

// hasType: the type, without the pointers, slices and type arguments around it, is one that the program has.
func (n progNames) hasType(t string) bool {
	for _, tok := range typeTokens(t) {
		if strings.Contains(tok, model.MajorWildcard) {
			if anyMatches(tok, n.types) {
				return true
			}
		} else if n.types[tok] {
			return true
		}
	}
	return false
}

// anyMatches: a name of the set is what the pattern names. `/v*` is the major of a Go module as the analysis reads it
// (model.MatchMajor: `/v` and the digits of a major of 2 or more), so a row that the analysis would not apply to a name is not
// counted as met by it: a module without a major in its path (or of v0, v1) does not meet `/v*`.
func anyMatches(pattern string, set map[string]bool) bool {
	for name := range set {
		if model.MatchMajor(pattern, name) {
			return true
		}
	}
	return false
}

// typeTokens are the names in a type written as a string (`*net/http.Request`, `Map<String, pkg#Req>`).
// The `*` of a `/v*` is part of the name, not a pointer.
func typeTokens(t string) []string {
	const hold = "\x00"
	toks := strings.FieldsFunc(strings.ReplaceAll(t, model.MajorWildcard, "/v"+hold), func(r rune) bool {
		switch r {
		case '*', '&', '[', ']', '(', ')', ',', ' ', '{', '}', ';', '<', '>', '?':
			return true
		}
		return false
	})
	for i := range toks {
		toks[i] = strings.ReplaceAll(toks[i], "/v"+hold, model.MajorWildcard)
	}
	return toks
}

// noteUnmatchedRules says on stderr that rules of the user's files met nothing in the program, apart from the ones that
// had something to meet only in a body that was left out. The result is not changed.
func noteUnmatchedRules(w io.Writer, un []report.UnmatchedRule) {
	var nothing, replaced []report.UnmatchedRule
	for _, u := range un {
		if u.OnlyInReplacedBodies {
			replaced = append(replaced, u)
		} else {
			nothing = append(nothing, u)
		}
	}
	if len(nothing) > 0 {
		fmt.Fprintf(w, "rivus: %d rule(s) of your rule files met nothing in the program (no function, call or type has that name; a library's public path is not the name the program uses when the extractor does not say it): %s. They are in summary.unmatched_rules\n", len(nothing), listedRules(nothing))
	}
	if len(replaced) > 0 {
		fmt.Fprintf(w, "rivus: %d rule(s) of your rule files had something to meet only in the bodies that were left out, so they are not applied there: %s. They are in summary.unmatched_rules (only_in_replaced_bodies)\n", len(replaced), listedRules(replaced))
	}
}

// listedRules spells out the first unmatchedShown rules of un.
func listedRules(un []report.UnmatchedRule) string {
	var parts []string
	for i, u := range un {
		if i == unmatchedShown {
			parts = append(parts, fmt.Sprintf("... %d more", len(un)-unmatchedShown))
			break
		}
		name := u.Symbol
		if name == "" {
			name = "type " + u.Type
		}
		parts = append(parts, fmt.Sprintf("%s %s (%s)", u.Role, name, u.File))
	}
	return strings.Join(parts, "; ")
}

// userRuleSet: the rule set is a file that the user gave with -rules, or one that the project brings. The built-in sets, the
// packs and the sets that rivus makes from flags or a query are not.
func userRuleSet(rs *model.RuleSet) bool {
	return rs.From == model.FromUser || rs.From == model.FromProject
}
