package gossa

import (
	"fmt"
	"path/filepath"
	"sort"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/goenv"

	"github.com/yagihash/rivus/internal/model"
)

// OwnOnly limits the source that is read to the project's own packages (-own-packages-only): what is under the load
// directory and under Dirs. The packages that the patterns name are always read.
type OwnOnly struct {
	// Dirs are more directories (absolute) whose packages are read (-allow-deps-under).
	Dirs []string
	// Read names dependencies to read too (-read-dep): the import path of a package, or PATH/... for it and what is
	// under it. What a named package imports is not read unless it is named too.
	Read []string
}

// leftOut returns the import paths of the dependencies (the standard library excepted, which is never read as packages)
// whose bodies are not read. A name of Read that covers no package of what was loaded is an error: to go on would read
// less than was asked for without saying so.
func (o *OwnOnly) leftOut(absDir string, pkgs []*packages.Package, depDirs []string, env goenv.Env) (map[string]bool, error) {
	underRoot := DepDirFilter(absDir, []string{absDir})
	underAllowed := DepDirFilter(absDir, o.Dirs)
	inDepDir := DepDirFilter(absDir, depDirs)
	// by import path, not by package: with tests, a package that the patterns name has other variants (the one built for the
	// test of a package it imports), and leaving one of them out would leave out the path
	initial, initialPath := map[*packages.Package]bool{}, map[string]bool{}
	for _, pkg := range pkgs {
		initial[pkg], initialPath[pkg.PkgPath] = true, true
	}
	goroot := goRoot(absDir, env)
	out := map[string]bool{}
	named := map[string]bool{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if pkg.Module == nil && !initial[pkg] && isStdlib(pkg, goroot) {
			return
		}
		read := initialPath[pkg.PkgPath]
		for _, n := range o.Read {
			if (model.BodyReplaced{Package: n}).Covers(pkg.PkgPath) {
				named[n], read = true, true
			}
		}
		dir := packageDir(pkg)
		if dir != "" && !filepath.IsAbs(dir) {
			dir = filepath.Join(absDir, dir)
		}
		// a module that a replace points to is the project only where it is under the load directory; a package of the
		// module cache or a vendor directory is a dependency wherever it lies
		if !read && !underAllowed(dir) && !(ProjectModule(pkg.Module) && underRoot(dir) && !inDepDir(dir)) {
			out[pkg.PkgPath] = true
		}
	})
	var unknown []string
	for _, n := range o.Read {
		if !named[n] {
			unknown = append(unknown, n)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("-read-dep %q: no package of that name in what the Go code imports", unknown[0])
	}
	return out, nil
}
