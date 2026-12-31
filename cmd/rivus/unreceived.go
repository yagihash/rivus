package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// noteUnreceivedLabels says on w, in one line, the labels of `used_as` in the user's files that no loaded rule takes, so
// that their sinks are not made: a rule file that was not given, mostly. A file of models with no rules is one to share,
// so it is not refused. Each label is said once, at its first place. It is for the rules that a run ends with: a pack
// that comes in after the code is read can bring the row that an `extend` adds to.
func noteUnreceivedLabels(w io.Writer, rules *model.Rules) {
	var places []string
	said := map[string]bool{}
	for _, rs := range rules.Sets {
		for _, u := range rs.Unreceived {
			if !said[u.Label] {
				said[u.Label] = true
				places = append(places, fmt.Sprintf("%s (%s:%d)", u.Label, rules.Written(rs.Origin), u.Line))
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
	line := fmt.Sprintf("rivus: warning: no loaded rule takes %d label(s) of used_as in your model files, so they make no sink (give the rule file with -rules, or add the label to the pairs of a rule): %s", n, strings.Join(places, "; "))
	fmt.Fprintln(w, sanitizeForTerminal([]byte(line)))
}
