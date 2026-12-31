package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// removalNotes are the places a user's rule file comes from, with what the line on stderr calls a file of each and the
// field of the report that names what it takes out.
var removalNotes = []struct {
	from        model.SetFrom
	file, field string
}{
	{model.FromProject, "this project model or rule file", "project_rules[]"},
	{model.FromUser, "this model or rule file of -rules", "rule_files[]"},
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
				sanitizeForTerminal([]byte(rules.Written(rs.Origin))), note.file, len(r.CancelledRows), len(r.CancelledRules), lost, len(r.ExtendedRows), len(r.ExtendedRules), len(r.RemovedSources), note.field)
		}
	}
}

// noteOutranked tells on w, on one line, the users' rows with match: implementations of which a fact is in effect at no
// implementation that the program has, since each of them has a row of its own for it. A row that lost at some of them
// only is in the report alone.
func noteOutranked(w io.Writer, rules *model.Rules) {
	var rows []string
	for _, note := range removalNotes {
		for _, rs := range rules.FileSets(note.from) {
			for _, row := range rules.Outranked(rs) {
				if row.LostEverywhere() {
					rows = append(rows, fmt.Sprintf("%s (%s)", row.Name, rules.Written(rs.Origin)))
				}
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	n := len(rows)
	if n > unmatchedShown {
		rows = append(rows[:unmatchedShown], fmt.Sprintf("... %d more", n-unmatchedShown))
	}
	fmt.Fprintf(w, "rivus: warning: %d row(s) of your model or rule files with `match: implementations` lost a fact at every implementation that the program has to the rows of those functions themselves: %s. They are in outranked_rows of rule_files[] and project_rules[]\n",
		n, sanitizeForTerminal([]byte(strings.Join(rows, "; "))))
}
