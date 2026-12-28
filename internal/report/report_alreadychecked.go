package report

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// CheckedCount is the number of flows that one check of already_checked took away (Summary.AlreadyChecked).
type CheckedCount struct {
	Label string `json:"label"`
	Flows int    `json:"flows"`
}

// checkedCounts counts the flows by check, sorted by label. A flow that several checks hide counts for each, once.
func checkedCounts(flows []*taint.CheckedFlow) []CheckedCount {
	by := map[string]int{}
	for _, f := range flows {
		seen := map[string]bool{}
		for _, c := range f.Checks {
			if !seen[c.Label] {
				seen[c.Label] = true
				by[c.Label]++
			}
		}
	}
	var out []CheckedCount
	for l, n := range by {
		out = append(out, CheckedCount{l, n})
	}
	slices.SortFunc(out, func(a, b CheckedCount) int { return strings.Compare(a.Label, b.Label) })
	return out
}

// ApplyChecked leaves out the flows of the categories that Apply leaves the findings out of. They are not counted in
// categories_excluded, which counts findings.
func (c *CategoryFilter) ApplyChecked(fs []*taint.CheckedFlow) []*taint.CheckedFlow {
	if !c.Active() {
		return fs
	}
	return slices.DeleteFunc(slices.Clone(fs), func(f *taint.CheckedFlow) bool {
		return !c.keeps(&taint.Finding{Category: f.Category, Categories: f.Categories})
	})
}

// withoutSnippets are the flows as -detail summary gives them.
func withoutSnippets(fs []*taint.CheckedFlow) []*taint.CheckedFlow {
	var out []*taint.CheckedFlow
	for _, f := range fs {
		c := *f
		c.Source.Snippet, c.Sink.Snippet = "", ""
		out = append(out, &c)
	}
	return out
}
