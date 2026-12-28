package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// Detail levels of the output.
const (
	DetailSummary = "summary" // findings without paths and snippets
	DetailSnippet = "snippet" // everything (default)
)

// DetailLevels are the detail levels: the one list that the check (ValidDetail), the help of -detail and the completion read.
var DetailLevels = []string{DetailSummary, DetailSnippet}

// ValidDetail reports whether level is a detail level.
func ValidDetail(level string) error {
	if level == "" || slices.Contains(DetailLevels, level) {
		return nil
	}
	return fmt.Errorf("unknown detail level %q (want %s)", level, strings.Join(DetailLevels, " or "))
}

// WithDetail returns a copy of the report reduced to the detail level. It
// keeps the agent's context small when only an overview is needed.
func (r *Report) WithDetail(level string) (*Report, error) {
	switch level {
	case "", DetailSnippet:
		return r, nil
	case DetailSummary:
		out := *r
		out.Sites = nil
		out.AlreadyChecked = withoutSnippets(r.AlreadyChecked)
		if rb := r.Summary.ReplacedBodies; rb != nil {
			c := *rb
			c.All = nil
			out.Summary.ReplacedBodies = &c
		}
		out.Findings = make([]*taint.Finding, len(r.Findings))
		for i, f := range r.Findings {
			c := *f
			c.Paths = nil
			c.Source.Snippet = ""
			c.Sink.Snippet = ""
			c.Uncertainties = nil
			for _, u := range f.Uncertainties {
				cu := *u
				cu.Snippet = ""
				c.Uncertainties = append(c.Uncertainties, &cu)
			}
			c.ReferenceNotes = nil
			for _, u := range f.ReferenceNotes {
				cu := *u
				cu.Snippet = ""
				c.ReferenceNotes = append(c.ReferenceNotes, &cu)
			}
			out.Findings[i] = &c
		}
		return &out, nil
	}
	return nil, fmt.Errorf("unknown detail level %q (want %s or %s)", level, DetailSummary, DetailSnippet)
}
