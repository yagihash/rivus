package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// noteRemovals tells on w, a line for each, the rule files of the analysed directory that take out of what rivus ships:
// the rows and rules they cancel, and the rows they replace with a fact left out. Which ones they are is in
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
		if len(r.CancelledRows)+len(r.CancelledRules)+lost == 0 {
			continue
		}
		told = append(told, rs.Origin)
		fmt.Fprintf(w, "rivus: warning: %s: this project rule file takes from what rivus ships (rows cancelled: %d, rules cancelled: %d, rows replaced without all their facts: %d); project_rules[]\n",
			sanitizeForTerminal([]byte(rs.Origin)), len(r.CancelledRows), len(r.CancelledRules), lost)
	}
}
