package main

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

// depKind is how rivus gets at the dependency of the input of a shape. It decides the arguments, the directory, the environment and what a
// measurement must show, so that they agree.
type depKind int

const (
	depNone        depKind = iota // nothing that rivus has to be told: the dependencies are not read (-no-deps)
	depDir                        // Go bigdep: the module in biglib/, named with -dep-dir
	depReplaced                   // Go wrapdep: a module below the program, which go.mod replaces by its directory
	depPubCache                   // Dart wrapdep and -place dep: a hosted package in pub-cache/, beside the program in app/
	depModuleCache                // Go, -place dep: a module in the program's own module cache, modcache/
)

// inLibrary says whether a symbol of rivus is in the library of a shape, for each kind of dependency that a measurement is checked for. The
// pub cache holds the only package there is besides the program's own (scalebench), so every other package is the library.
var inLibrary = map[depKind]func(symbol string) bool{
	depReplaced: func(s string) bool { return strings.Contains(s, "wraplib") },
	depPubCache: func(s string) bool {
		return strings.HasPrefix(s, "package:") && !strings.HasPrefix(s, "package:scalebench/")
	},
	depModuleCache: func(s string) bool { return strings.Contains(s, "example.invalid/") },
}

// placeDep is the fixed flag of gen-scale that puts the library of a shape in a dependency.
const placeFlag, placeDep = "place", "dep"

func (s *Shape) dependency() depKind {
	switch {
	case s.Gen != genBench:
		return depNone
	case s.GenShapes == "wrapdep" && s.Lang == "dart":
		return depPubCache
	case s.GenShapes == "wrapdep":
		return depReplaced
	case s.GenShapes == "bigdep" && s.Lang == "go":
		return depDir
	case s.Fixed[placeFlag] == placeDep && s.Lang == "go":
		return depModuleCache
	case s.Fixed[placeFlag] == placeDep && s.Lang == "dart":
		return depPubCache
	}
	return depNone
}

// rivusArgs are the arguments of rivus for the shape.
func (s *Shape) rivusArgs() []string {
	args := rivusArgs
	switch s.Lang {
	case "dart":
		args = dartRivusArgs
	case "rust":
		args = rustRivusArgs
	}
	switch s.dependency() {
	case depDir:
		i := slices.Index(args, "-no-deps")
		return slices.Concat(args[:i], []string{"-dep-dir", "biglib"}, args[i+1:])
	case depReplaced, depPubCache, depModuleCache:
		return slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "-no-deps" })
	}
	return args
}

// place is where rivus runs for the input generated in dir, and what is added to its environment.
func (s *Shape) place(dir string) (runDir string, env []string) {
	abs := func(name string) string { // a relative path would be read from the directory rivus runs in
		p := filepath.Join(dir, name)
		if a, err := filepath.Abs(p); err == nil {
			return a
		}
		return p
	}
	switch s.dependency() {
	case depPubCache:
		return filepath.Join(dir, "app"), []string{"PUB_CACHE=" + abs("pub-cache")}
	case depModuleCache:
		// only the module cache of the input is read, and nothing is fetched
		return dir, []string{"GOMODCACHE=" + abs("modcache"), "GOFLAGS=", "GOPROXY=off", "GOWORK=off", "GOTOOLCHAIN=local"}
	}
	return dir, nil
}

// checkDepRead fails when the output says that the dependency was not read: the counts are then of guesses at its calls, not of its code. An
// input with a module or pub cache must also have functions that rivus counts as a dependency's, or the library was read as the project's (or
// not at all).
func (s *Shape) checkDepRead(out io.ReadSeeker) error {
	isLib, ok := inLibrary[s.dependency()]
	if !ok {
		return nil
	}
	if kind := s.dependency(); kind == depModuleCache || kind == depPubCache {
		if _, err := out.Seek(0, io.SeekStart); err != nil {
			return err
		}
		_, summary, err := readOutput(out)
		if err != nil {
			return fmt.Errorf("the output of rivus is not JSON: %w", err)
		}
		if summary.DependencySites.Functions == 0 {
			return fmt.Errorf("the dependency was not read (summary.dependency_sites.dependency_functions is 0)")
		}
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		return err
	}
	var guessed string
	err := eachUncertainty(out, func(kind, symbol string) {
		if kind == "missing_source" || (kind == "unmodeled_library_call" && isLib(symbol)) {
			guessed = kind + " " + symbol
		}
	})
	if err != nil {
		return fmt.Errorf("the output of rivus is not JSON: %w", err)
	}
	if guessed != "" {
		return fmt.Errorf("the dependency was not read (%s): the counts are of guesses", guessed)
	}
	return nil
}
