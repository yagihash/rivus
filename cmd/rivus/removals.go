package main

import (
	"fmt"
	"io"

	"github.com/yagihash/rivus/internal/model"
)

// removalNotes are the places a user's rule file comes from, with what the line on stderr calls a file of each and the
// field of the report that names what it takes out.
var removalNotes = []struct {
	from        model.SetFrom
	file, field string
}{
	{model.FromProject, "this project rule file", "project_rules[]"},
	{model.FromUser, "this rule file of -rules", "rule_files[]"},
}

// noteRemovals tells on w, a line for each, the user's rule files that take out of what rivus ships, or may: the rows and
// rules they cancel, the rows they replace with a fact left out, what they add to built-in rows and rules that can hide a
// finding, and the places they say are no source. Which ones they are is in the report (removalNotes); the line quotes
// nothing of a file. It is for the rules that a run ends with: a pack that comes in after the code is read can add to
// what a file takes out.
func noteRemovals(w io.Writer, rules *model.Rules) {
	for _, note := range removalNotes {
		for _, rs := range rules.FileSets(note.from) {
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
			fmt.Fprintf(w, "rivus: warning: %s: %s takes from what rivus ships (rows cancelled: %d, rules cancelled: %d, rows replaced without all their facts: %d, rows extended with checks or moves: %d, checks added to rules: %d, places set to no source: %d); %s\n",
				sanitizeForTerminal([]byte(rs.Origin)), note.file, len(r.CancelledRows), len(r.CancelledRules), lost, len(r.ExtendedRows), len(r.ExtendedRules), len(r.RemovedSources), note.field)
		}
	}
}
