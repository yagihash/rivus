package main

import (
	"fmt"
	"regexp"
	"slices"
)

// -read-dep and -read-deps say which Dart dependencies are read: the named ones only, or all of them. Without either,
// all of them are read, unless -no-deps. The rule is here: the extractor is only told the names, and reports what it left out.

var dartDepName = regexp.MustCompile(`^package:[A-Za-z_][A-Za-z0-9_]*$`)

// readDepNames are the names of -read-dep, once each and in a fixed order (the order they were given in says nothing).
func (c *common) readDepNames() []string { return sortedUnique(c.readDep) }

// checkReadDeps refuses the flags that say two things, a name that is not one, and -read-dep in a run that has no Dart code
// to apply it to (it would read as though it had narrowed something).
func (c *common) checkReadDeps(langs []string) error {
	switch {
	case c.noDeps && len(c.readDep) > 0:
		return fmt.Errorf("-no-deps reads no dependency and -read-dep reads the named ones: give one of the two")
	case c.noDeps && c.readAllDeps:
		return fmt.Errorf("-no-deps reads no dependency and -read-deps reads them all: give one of the two")
	case c.readAllDeps && len(c.readDep) > 0:
		return fmt.Errorf("-read-deps reads every dependency and -read-dep only the named ones: give one of the two")
	}
	for _, n := range c.readDep {
		if !dartDepName.MatchString(n) {
			return fmt.Errorf("-read-dep %q: not the name of a Dart package (package:name)", n)
		}
	}
	if len(c.readDep) > 0 && !slices.Contains(langs, langDart) {
		return fmt.Errorf("-read-dep is for the dependencies of Dart code, and no Dart code is analysed")
	}
	return nil
}
