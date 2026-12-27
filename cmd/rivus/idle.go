package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// noteIdleLines says on w, in one line, the lines of the user's model files that change nothing, so that what was written
// is not taken to have worked. It is for the rules that a run ends with, as noteUnreceivedLabels is.
func noteIdleLines(w io.Writer, rules *model.Rules) {
	var places []string
	for _, rs := range rules.Sets {
		for _, x := range rs.Idle {
			places = append(places, fmt.Sprintf("%s (%s:%d: %s)", x.Key, rs.Origin, x.Line, x.Why))
		}
	}
	if len(places) == 0 {
		return
	}
	n := len(places)
	if n > unmatchedShown {
		places = append(places[:unmatchedShown], fmt.Sprintf("... %d more", n-unmatchedShown))
	}
	line := fmt.Sprintf("rivus: warning: %d line(s) of your model files change nothing: %s", n, strings.Join(places, "; "))
	fmt.Fprintln(w, sanitizeForTerminal([]byte(line)))
}
