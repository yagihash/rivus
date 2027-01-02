package gossa

import (
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// wholeModules are the main modules whose every package was asked for: the load is at the root of the module and one of
// the patterns is all of it. Only of such a module is every caller of what is under internal/ among the packages loaded.
// Any other way of naming the packages says no, also when it happens to name them all. So does a module below it whose
// path is below its own: Go lets that one import what is under internal/, and "./..." does not load it.
func wholeModules(dir string, patterns []string, pkgs []*packages.Package) []string {
	root := resolved(dir)
	var nested []string
	for _, d := range nestedModules(root) {
		nested = append(nested, declaredModule(d))
	}
	var out []string
	for _, pkg := range pkgs {
		m := pkg.Module
		if m == nil || !m.Main || resolved(m.Dir) != root || slices.Contains(out, m.Path) ||
			slices.ContainsFunc(nested, func(n string) bool { return strings.HasPrefix(n, m.Path+"/") }) {
			continue
		}
		if slices.ContainsFunc(patterns, func(p string) bool { return p == "./..." || p == m.Path+"/..." || p == "all" }) {
			out = append(out, m.Path)
		}
	}
	return out
}
