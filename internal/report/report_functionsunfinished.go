package report

import (
	"sort"

	"github.com/yagihash/rivus/internal/taint"
)

// FunctionsUnfinished are the functions that were still to be analysed when -timeout or -stop-memory stopped the analysis. A
// function that was being analysed when the run stopped is in FunctionsCut ("run_timeout" or "memory_stop"), not here.
type FunctionsUnfinished struct {
	Functions    int `json:"functions"`
	Project      int `json:"project"`
	Dependencies int `json:"dependencies"`
	// NotAnalyzed is how many of Functions were never analysed: nothing in their bodies is in the result. The rest were
	// analysed, and were to be analysed again: what they have may miss flows.
	NotAnalyzed int `json:"not_analyzed"`
	// Top are the first ten: the project's functions first, then the ones never analysed, then by name.
	Top []UnfinishedFunction `json:"top"`
}

// UnfinishedFunction is one function that was still to be analysed.
type UnfinishedFunction struct {
	Func string `json:"func"`
	// Package is the unit the function belongs to (the Go package, the Dart package, the Rust crate).
	Package    string `json:"package"`
	Dependency bool   `json:"dependency"`
	Analyzed   bool   `json:"analyzed"`
}

// FunctionsUnfinishedOf is the summary of the unfinished functions of an analysis. nil when there are none.
func FunctionsUnfinishedOf(all []taint.UnfinishedFunc) *FunctionsUnfinished {
	if len(all) == 0 {
		return nil
	}
	all = append([]taint.UnfinishedFunc(nil), all...)
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Dependency != b.Dependency {
			return !a.Dependency
		}
		if a.Analyzed != b.Analyzed {
			return !a.Analyzed
		}
		return a.Func < b.Func
	})
	out := &FunctionsUnfinished{Functions: len(all)}
	for _, f := range all {
		if f.Dependency {
			out.Dependencies++
		} else {
			out.Project++
		}
		if !f.Analyzed {
			out.NotAnalyzed++
		}
		if len(out.Top) < maxCutFunctions {
			out.Top = append(out.Top, UnfinishedFunction{Func: f.Func, Package: taint.UnitOf(f.Func), Dependency: f.Dependency, Analyzed: f.Analyzed})
		}
	}
	return out
}
