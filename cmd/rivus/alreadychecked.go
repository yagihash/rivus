package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// unusedChecks are the rows of summary.unmatched_rules for the items of already_checked of the user's files that were
// put on no value (applied has those that were). An item of a row that unmatched already lists as meeting nothing is
// not said again.
func unusedChecks(sets []*model.RuleSet, applied map[model.Guarantee]bool, unmatched []report.UnmatchedRule, names ruleNames) []report.UnmatchedRule {
	rows := map[model.Guarantee]report.UnmatchedRule{}
	var add func(rs *model.RuleSet)
	add = func(rs *model.RuleSet) {
		if rs == nil {
			return
		}
		for _, s := range rs.Sources {
			for _, items := range s.Guarantees {
				for _, g := range items {
					if g.Bundled || applied[g] {
						continue
					}
					u := report.UnmatchedRule{Role: sites.RoleSource, Kind: s.Kind, File: names.of(g.File), AlreadyChecked: g.Check, Line: g.Line,
						Symbol: cmp.Or(s.Symbol, s.Field, s.Marker), Type: cmp.Or(s.Type, s.Extends)}
					if slices.ContainsFunc(unmatched, func(o report.UnmatchedRule) bool {
						return o.Role == u.Role && o.File == u.File && o.Symbol == u.Symbol && o.Type == u.Type && len(o.At) == 0 && !o.BodyRead && !o.NoSource
					}) {
						continue
					}
					rows[g] = u
				}
			}
		}
		add(rs.ByExtends)
		add(rs.ByNames)
	}
	for _, rs := range sets {
		add(rs)
	}
	var out []report.UnmatchedRule
	items := make([]model.Guarantee, 0, len(rows))
	for g := range rows {
		items = append(items, g)
	}
	slices.SortFunc(items, model.CompareGuarantees)
	for _, g := range items {
		out = append(out, rows[g])
	}
	return out
}

// noteUnusedChecks says on stderr that items of already_checked had no value to check.
func noteUnusedChecks(w io.Writer, un []report.UnmatchedRule) {
	if len(un) == 0 {
		return
	}
	var parts []string
	for i, u := range un {
		if i == unmatchedShown {
			parts = append(parts, fmt.Sprintf("... %d more", len(un)-unmatchedShown))
			break
		}
		parts = append(parts, fmt.Sprintf("%s of %s (%s:%d)", u.AlreadyChecked, cmp.Or(u.Symbol, "type "+u.Type), u.File, u.Line))
	}
	fmt.Fprintf(w, "rivus: %d already_checked item(s) of your model or rule files were put on no value (no value of the source was met, or another row makes the same place a source and does not say the same check): %s. They are in summary.unmatched_rules (already_checked)\n", len(un), sanitizeForTerminal([]byte(strings.Join(parts, "; "))))
}
