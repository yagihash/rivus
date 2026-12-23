package report

import (
	"cmp"
	"slices"
)

// ReplacedBodies is what was taken out of the program by the rows of the rule files with replaces_bodies and, for the
// code of the project, by the declarations of packages and types with own_code too.
type ReplacedBodies struct {
	// Functions is how many functions the rows left out, the closures made in them included: a call of one is the model's
	// row. What the declarations left out is counted in summary.body_replaced_packages and body_replaced_types.
	Functions int `json:"functions"`
	// Project is how many functions of the source of the project's own code were left out. What the Go compiler makes of one
	// (the instances of a generic function, the wrappers of a method) is counted once, so it can be less than what Functions
	// counts of the project. WithModel of them have a model row, WithoutModel have none (a closure
	// that was left out with the function it is made in).
	Project      int `json:"project,omitempty"`
	WithModel    int `json:"with_model,omitempty"`
	WithoutModel int `json:"without_model,omitempty"`
	// Sinks is how many sink sites (as "rivus sites" counts them) the bodies of the Project functions had: no finding is
	// made at them any more. A sink reached by a call of a function value is not counted.
	Sinks int `json:"sinks,omitempty"`
	// Top are the first ten of All. All are the Project functions, the most sinks first, then by name; not there with
	// -detail summary.
	Top []ReplacedFunction `json:"top,omitempty"`
	All []ReplacedFunction `json:"all,omitempty"`
	// ReachedOnlyFromReplaced is how many named functions of the project are called by nothing but the functions that were
	// left out. They are analysed all the same: they cannot be told from the functions that are called from outside.
	ReachedOnlyFromReplaced int `json:"reached_only_from_replaced,omitempty"`
	// UnmatchedRows are the rows that stand for bodies and met no function of the program.
	UnmatchedRows []ReplacedRow `json:"unmatched_rows,omitempty"`
}

// ReplacedFunction is one function of the project whose body was left out.
type ReplacedFunction struct {
	Func string `json:"func"`
	// Package is the unit the function belongs to (the Go package, the Dart package, the Rust crate).
	Package  string `json:"package"`
	HasModel bool   `json:"has_model"`
	Sinks    int    `json:"sinks"`
}

// SetProject sets the counts and the lists from the functions of the project that were left out, in any order.
func (r *ReplacedBodies) SetProject(fs []ReplacedFunction) {
	slices.SortFunc(fs, func(a, b ReplacedFunction) int {
		return cmp.Or(cmp.Compare(b.Sinks, a.Sinks), cmp.Compare(a.Func, b.Func))
	})
	r.Project = len(fs)
	for _, f := range fs {
		if f.HasModel {
			r.WithModel++
		} else {
			r.WithoutModel++
		}
		r.Sinks += f.Sinks
	}
	r.All = fs
	r.Top = fs[:min(len(fs), maxCutFunctions)]
}

// ReplacedRow is a row as its rule file has it.
type ReplacedRow struct {
	Symbol string `json:"symbol"`
	File   string `json:"file"`
}
