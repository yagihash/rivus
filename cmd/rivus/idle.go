package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// noteIdleLines says on w, in one line, the lines of the user's files that change nothing, so that what was written is
// not taken to have worked. It is for the rules that a run ends with, as noteUnreceivedLabels is. The `extend`s of a
// pack that is not loaded are noteUnloadedExtends'.
func noteIdleLines(w io.Writer, rules *model.Rules) {
	noteLines(w, rules, "rivus: warning: %d line(s) of your model or rule files change nothing, wholly or in the part named",
		func(_ string, x model.IdleLine) bool { return x.PackNotLoadedFor == "" })
}

// noteUnloadedExtends says on w the `extend`s that are not applied because the pack of their row is not loaded, apart
// from those that listed (summary.unmatched_rules, which is said by itself) names already. It is for a command that has
// read the program: without one, no pack is loaded for its use.
func noteUnloadedExtends(w io.Writer, rules *model.Rules, listed []report.UnmatchedRule) {
	noteLines(w, rules, "rivus: warning: %d extend(s) of your model or rule files are not applied", func(file string, x model.IdleLine) bool {
		return x.PackNotLoadedFor != "" && !slices.ContainsFunc(listed, func(u report.UnmatchedRule) bool {
			return u.File == file && u.Symbol+u.Type == x.PackNotLoadedFor
		})
	})
}

// noteLines says the lines that keep takes, after head, which counts them.
func noteLines(w io.Writer, rules *model.Rules, head string, keep func(file string, x model.IdleLine) bool) {
	var places []string
	for _, rs := range rules.Sets {
		for _, x := range rs.Idle {
			if keep(rules.Written(rs.Origin), x) {
				places = append(places, fmt.Sprintf("%s (%s:%d: %s)", x.Key, rules.Written(rs.Origin), x.Line, x.Why))
			}
		}
	}
	if len(places) == 0 {
		return
	}
	n := len(places)
	if n > unmatchedShown {
		places = append(places[:unmatchedShown], fmt.Sprintf("... %d more", n-unmatchedShown))
	}
	line := fmt.Sprintf(head, n) + ": " + strings.Join(places, "; ")
	fmt.Fprintln(w, sanitizeForTerminal([]byte(line)))
}
