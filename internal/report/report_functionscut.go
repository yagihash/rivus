package report

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// FunctionsCut are the functions whose analysis a limit stopped, from the depth_limit notes that name a function.
type FunctionsCut struct {
	Functions    int `json:"functions"`
	Project      int `json:"project"`
	Dependencies int `json:"dependencies"`
	// Top are the first ten: the project's functions first, then by name.
	Top []CutFunction `json:"top"`
}

// CutFunction is one function that a limit stopped.
type CutFunction struct {
	Func string `json:"func"`
	// Package is the unit the function belongs to (the Go package, the Dart package, the Rust crate).
	Package    string `json:"package"`
	Dependency bool   `json:"dependency"`
	// Limit is "budget" (the work limit), "func_timeout" (-func-timeout) or "run_timeout" (-timeout).
	Limit string `json:"limit"`
	// AvoidWith is the flag that keeps the body of a dependency from being read, so that its calls are the model's:
	// "-body-replaced <package>". Absent for a function of the project, whose body is always read.
	AvoidWith string `json:"avoid_with,omitempty"`
	// HasModel says whether a model has a row for a dependency's function: when it has none, a call of the function (its body
	// not being read) is an unmodeled_library_call, and a row for it is what would say what it does. Absent for a function of the project.
	HasModel *bool `json:"has_model,omitempty"`
	// TreatedAs is "unread_dependency" for a function of a dependency whose partial summary was not used: the analysis was run again
	// with its body left out (summary.reanalysis), as for a package declared with -body-replaced. Absent otherwise.
	TreatedAs string `json:"treated_as,omitempty"`
}

// TreatedUnreadDependency is the CutFunction.TreatedAs of a function that was left out of the analysis after a limit stopped it.
const TreatedUnreadDependency = "unread_dependency"

const maxCutFunctions = 10

// cutLimits are the prefixes of the detail of a depth_limit note of a stopped function.
var cutLimits = []string{"budget", "func_timeout", "run_timeout"}

// CutFunctionsOf lists the functions that a limit stopped, the project's first and then by name. nil when none was.
func CutFunctionsOf(us []*taint.Uncertainty) []CutFunction {
	var all []CutFunction
	for _, u := range us {
		if u.Kind != taint.KindDepthLimit || u.Func == "" {
			continue
		}
		limit := ""
		for _, l := range cutLimits {
			if strings.HasPrefix(u.Detail, l+":") {
				limit = l
			}
		}
		if limit == "" {
			continue
		}
		c := CutFunction{Func: u.Func, Package: taint.UnitOf(u.Func), Dependency: u.Dependency, Limit: limit}
		if c.Dependency && c.Package != "" {
			c.AvoidWith = "-body-replaced " + c.Package
		}
		all = append(all, c)
	}
	sortCut(all)
	return all
}

func sortCut(all []CutFunction) {
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Dependency != b.Dependency {
			return !a.Dependency
		}
		return a.Func < b.Func
	})
}

// FunctionsCutOf lists the functions that a limit stopped. nil when none was.
func FunctionsCutOf(us []*taint.Uncertainty) *FunctionsCut {
	return FunctionsCutFrom(CutFunctionsOf(us))
}

// FunctionsCutFrom is the summary of a list of cut functions (CutFunctionsOf, with the ones of earlier rounds added). nil when it is empty.
func FunctionsCutFrom(all []CutFunction) *FunctionsCut {
	if len(all) == 0 {
		return nil
	}
	all = append([]CutFunction(nil), all...)
	sortCut(all)
	out := &FunctionsCut{Functions: len(all)}
	for _, c := range all {
		if c.Dependency {
			out.Dependencies++
		} else {
			out.Project++
		}
	}
	out.Top = all
	if len(out.Top) > maxCutFunctions {
		out.Top = out.Top[:maxCutFunctions]
	}
	return out
}
