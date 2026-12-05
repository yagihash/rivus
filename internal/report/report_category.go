package report

import (
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/taint"
)

// CategoryExcluded is a category whose findings were left out of the output, and how many.
type CategoryExcluded struct {
	Category string `json:"category"`
	Findings int    `json:"findings"`
}

// CategoryFilter says which findings are reported, by category. Include (when not empty) are the only categories reported;
// Exclude are the categories left out. They are not combined (the command refuses both).
type CategoryFilter struct {
	Include, Exclude []string
}

// Active reports whether the filter leaves anything out by itself.
func (c *CategoryFilter) Active() bool {
	return c != nil && (len(c.Include) > 0 || len(c.Exclude) > 0)
}

// keeps reports whether a finding stays. A finding with several categories (Categories, the first is Category) stays when it
// has one that is included, and is left out when all of them are left out.
func (c *CategoryFilter) keeps(f *taint.Finding) bool {
	cats := f.Categories
	if len(cats) == 0 {
		cats = []string{f.Category}
	}
	for _, k := range cats {
		if len(c.Include) > 0 {
			if slices.Contains(c.Include, k) {
				return true
			}
		} else if !slices.Contains(c.Exclude, k) {
			return true
		}
	}
	return false
}

// Apply returns the findings that stay, and the categories (by the first category of the finding) of those that do not, with the
// counts, sorted by category. Nothing is changed in the analysis: it is the list of findings that is cut.
func (c *CategoryFilter) Apply(fs []*taint.Finding) ([]*taint.Finding, []CategoryExcluded) {
	if !c.Active() {
		return fs, nil
	}
	kept := make([]*taint.Finding, 0, len(fs))
	dropped := map[string]int{}
	for _, f := range fs {
		if c.keeps(f) {
			kept = append(kept, f)
		} else {
			dropped[f.Category]++
		}
	}
	var out []CategoryExcluded
	for k, n := range dropped {
		out = append(out, CategoryExcluded{Category: k, Findings: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Category < out[j].Category })
	return kept, out
}
