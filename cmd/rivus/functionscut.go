package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/report"
)

// functionsCutNote is the note on the standard error for the functions that a limit stopped: the first ones, their packages, and for
// the packages of dependencies the flag that keeps their bodies from being read. Nothing is advised for the project's own functions
// (their bodies are always read). Every line ends with a newline.
func functionsCutNote(fc *report.FunctionsCut) string {
	var b strings.Builder
	fmt.Fprintf(&b, "rivus: %d function(s) were stopped by a limit (%d of the project, %d of dependencies); their summaries may miss flows: summary.functions_cut\n", fc.Functions, fc.Project, fc.Dependencies)
	avoid := map[string]bool{}
	var pkgs []string
	for i, c := range fc.Top {
		if i < 3 {
			fmt.Fprintf(&b, "rivus:   %s (package %s, %s)\n", c.Func, c.Package, c.Limit)
		}
		if c.AvoidWith != "" && !avoid[c.Package] {
			avoid[c.Package] = true
			pkgs = append(pkgs, c.Package)
		}
	}
	sort.Strings(pkgs)
	for _, p := range pkgs {
		fmt.Fprintf(&b, "rivus:   to leave the body of a dependency unread and use its model instead: -body-replaced %s\n", p)
	}
	return b.String()
}
