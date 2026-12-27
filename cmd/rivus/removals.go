package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// noteRemovals tells on w, a line for each, the rule files of the analysed directory that take out of what rivus ships,
// or may: the rows and rules they cancel, the rows they replace with a fact left out, what they add to built-in rows and
// rules that can hide a finding, and the places they say are no source. Which ones they are is in
// project_rules[] of the report; the line quotes nothing of a file. It is for the rules that a run ends with: a pack
// that comes in after the code is read can add to what a file takes out.
func noteRemovals(w io.Writer, rules *model.Rules) {
	var told []string
	for _, rs := range rules.Sets {
		if !rs.Project || slices.Contains(told, rs.Origin) {
			continue
		}
		r := rs.Removals
		lost := 0
		for _, row := range r.ReplacedRows {
			if len(row.Dropped) > 0 {
				lost++
			}
		}
		if len(r.CancelledRows)+len(r.CancelledRules)+lost+len(r.ExtendedRows)+len(r.ExtendedRules)+len(r.RemovedSources) == 0 {
			continue
		}
		told = append(told, rs.Origin)
		fmt.Fprintf(w, "rivus: warning: %s: this project rule file takes from what rivus ships (rows cancelled: %d, rules cancelled: %d, rows replaced without all their facts: %d, rows extended with checks or moves: %d, checks added to rules: %d, places set to no source: %d); project_rules[]\n",
			sanitizeForTerminal([]byte(rs.Origin)), len(r.CancelledRows), len(r.CancelledRules), lost, len(r.ExtendedRows), len(r.ExtendedRules), len(r.RemovedSources))
	}
}
