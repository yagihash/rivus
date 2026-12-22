package main

import (
	"fmt"
	"regexp"
	"slices"
)

// -own-packages-only reads the project's own packages (what is under -C, and the packages under -allow-deps-under) and
// leaves the dependencies out; -read-dep adds named ones. Without it, every dependency is read, unless -no-deps. The flag
// means the same for every language; a language whose extractor cannot do it yet refuses it. The rule is here: the
// extractor is only told what to do, and reports what it left out.

var dartDepName = regexp.MustCompile(`^package:[A-Za-z_][A-Za-z0-9_]*$`)

// ownPackagesLangs are the languages that can read the project's own packages only.
var ownPackagesLangs = []string{langDart}

// readDepNames are the names of -read-dep, once each and in a fixed order (the order they were given in says nothing).
func (c *common) readDepNames() []string { return sortedUnique(c.readDep) }

// checkOwnPackages refuses -own-packages-only and -read-dep where they cannot be followed: with each other's opposite, with a
// name that is not one, and with code of a language that cannot do it (to ignore it would read as though it had narrowed
// something). irFile says that the program is read from -ir, where there is no source to choose from.
func (c *common) checkOwnPackages(langs []string, irFile bool) error {
	switch {
	case len(c.readDep) > 0 && !c.ownPackagesOnly:
		return fmt.Errorf("-read-dep adds a dependency to -own-packages-only, and without it every dependency is read: give both")
	case !c.ownPackagesOnly:
		return nil
	case c.noDeps:
		return fmt.Errorf("-no-deps and -own-packages-only both say which dependencies are read: give one of the two")
	case irFile:
		return fmt.Errorf("-own-packages-only chooses what source is read, and -ir reads none")
	}
	for _, n := range c.readDep {
		if !dartDepName.MatchString(n) {
			return fmt.Errorf("-read-dep %q: not the name of a Dart package (package:name)", n)
		}
	}
	for _, l := range langs {
		if !slices.Contains(ownPackagesLangs, l) {
			name := map[string]string{langGo: "Go", langRust: "Rust"}[l]
			return fmt.Errorf("-own-packages-only is not supported for %s yet (only for Dart): leave it out, or analyse the Dart code alone with -lang dart", name)
		}
	}
	return nil
}
