package report

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
)

// FunctionsSkipped is what the extractor could not read, function by function.
type FunctionsSkipped struct {
	Functions    int `json:"functions"`
	Project      int `json:"project"`
	Dependencies int `json:"dependencies"`
	// Crates are the units, the project's first, then by the number of functions (at most 10).
	Crates []SkippedCrate `json:"crates"`
}

// SkippedCrate is a unit (a crate) with functions that were skipped.
type SkippedCrate struct {
	Crate      string `json:"crate"`
	Dependency bool   `json:"dependency"`
	Functions  int    `json:"functions"`
	// Why is the reason that most of the functions have; WhyOther is how many have another one.
	Why      string `json:"why"`
	WhyOther int    `json:"why_other,omitempty"`
	// Examples are the first three functions.
	Examples []string `json:"examples"`
}

// maxSkippedCrates is how many crates summary.functions_skipped lists; maxSkippedExamples how many functions of each.
const (
	maxSkippedCrates   = 10
	maxSkippedExamples = 3
)

// FunctionsSkippedOf counts the functions that an extractor skipped. nil when there are none.
func FunctionsSkippedOf(skipped []ir.FnSkipped) *FunctionsSkipped {
	if len(skipped) == 0 {
		return nil
	}
	out := &FunctionsSkipped{Crates: []SkippedCrate{}}
	type key struct {
		unit string
		dep  bool
	}
	by := map[key]*SkippedCrate{}
	reasons := map[key]map[string]int{}
	var order []key
	for _, f := range skipped {
		out.Functions++
		if f.Dependency {
			out.Dependencies++
		} else {
			out.Project++
		}
		k := key{f.Unit, f.Dependency}
		c := by[k]
		if c == nil {
			c = &SkippedCrate{Crate: f.Unit, Dependency: f.Dependency, Examples: []string{}}
			by[k] = c
			reasons[k] = map[string]int{}
			order = append(order, k)
		}
		c.Functions++
		reasons[k][f.Why]++
		if len(c.Examples) < maxSkippedExamples {
			c.Examples = append(c.Examples, f.Func)
		}
	}
	for _, k := range order {
		c := by[k]
		best, n := "", -1
		for why, cnt := range reasons[k] {
			if cnt > n || (cnt == n && why < best) {
				best, n = why, cnt
			}
		}
		c.Why, c.WhyOther = best, c.Functions-n
		out.Crates = append(out.Crates, *c)
	}
	sort.SliceStable(out.Crates, func(i, j int) bool {
		a, b := out.Crates[i], out.Crates[j]
		if a.Dependency != b.Dependency {
			return !a.Dependency
		}
		if a.Functions != b.Functions {
			return a.Functions > b.Functions
		}
		return a.Crate < b.Crate
	})
	if len(out.Crates) > maxSkippedCrates {
		out.Crates = out.Crates[:maxSkippedCrates]
	}
	return out
}
