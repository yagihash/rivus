package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// -own-packages-only reads the project's own packages (what is under -C, and the packages under -allow-deps-under) and
// leaves the dependencies out; -read-dep adds named ones. Without it, every dependency is read, unless -no-deps. The flag
// means the same for every language. The rule of the flags is here: the extractor is only told what to do, and reports
// what it left out.

var (
	dartDepName = regexp.MustCompile(`^package:[A-Za-z_][A-Za-z0-9_]*$`)
	crateName   = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// readDepNames are the names of -read-dep, once each and in a fixed order (the order they were given in says nothing).
func (c *common) readDepNames() []string { return sortedUnique(c.readDep) }

// readDepLang is the language of the code that a name of -read-dep is of: package:NAME is Dart's; a name with a `.` or a
// `/` is a Go import path; a plain name is a Rust crate where there is Rust code, and a Go import path otherwise.
func readDepLang(name string, langs []string) (string, error) {
	hasGo, hasRust := slices.Contains(langs, langGo), slices.Contains(langs, langRust)
	switch {
	case strings.HasPrefix(name, "package:"):
		if !dartDepName.MatchString(name) {
			return "", fmt.Errorf("-read-dep %q: not the name of a Dart package (package:name)", name)
		}
		if !slices.Contains(langs, langDart) {
			return "", fmt.Errorf("-read-dep %q: a Dart package, and there is no Dart code to read", name)
		}
		return langDart, nil
	case !hasGo && !hasRust:
		return "", fmt.Errorf("-read-dep %q: not the name of a Dart package (package:name)", name)
	case hasRust && crateName.MatchString(name):
		return langRust, nil
	case hasGo:
		if err := model.CheckPackage(name); err != nil {
			return "", fmt.Errorf("-read-dep: %w", err)
		}
		return langGo, nil
	}
	return "", fmt.Errorf("-read-dep %q: not the name of a Rust crate", name)
}

// checkOwnPackages refuses -own-packages-only and -read-dep where they cannot be followed: with each other's opposite, or
// with a name that is not one of a language that is read; and it sorts the names by that language. irFile says that the
// program is read from -ir, where there is no source to choose from.
func (c *common) checkOwnPackages(langs []string, irFile bool) error {
	c.readDepsOf = nil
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
	for _, n := range c.readDepNames() {
		l, err := readDepLang(n, langs)
		if err != nil {
			return err
		}
		if c.readDepsOf == nil {
			c.readDepsOf = map[string][]string{}
		}
		c.readDepsOf[l] = append(c.readDepsOf[l], n)
	}
	return nil
}

// checkAllowDepsUnder refuses a directory of -allow-deps-under that is not there: it would allow nothing, and the user
// would take the dependencies under it to have been read. It is for every language, before any code is read.
func (c *common) checkAllowDepsUnder() error {
	for _, d := range c.allowDepsUnder {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			return fmt.Errorf("-allow-deps-under %q: there is no directory of that path (a relative one is taken from where rivus runs)", d)
		}
	}
	return nil
}

// allowedDirs are the directories of -allow-deps-under, absolute (a relative one is taken from where rivus runs, as the
// Dart extractor does).
func (c *common) allowedDirs() ([]string, error) {
	var out []string
	for _, d := range c.allowDepsUnder {
		a, err := filepath.Abs(d)
		if err != nil {
			return nil, fmt.Errorf("-allow-deps-under %q: %w", d, err)
		}
		out = append(out, a)
	}
	return out, nil
}

// rustOwnArgs are the flags of the Rust extractor for -own-packages-only.
func (c *common) rustOwnArgs() ([]string, error) {
	if !c.ownPackagesOnly {
		return nil, nil
	}
	args := []string{"--own-packages-only"}
	for _, n := range c.readDepsOf[langRust] {
		args = append(args, "--read-dep", n)
	}
	dirs, err := c.allowedDirs()
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		args = append(args, "--allow-deps-under", d)
	}
	return args, nil
}
