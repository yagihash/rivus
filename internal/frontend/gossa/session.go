package gossa

import (
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Session is one load of many directories that Load then shares. `go list` and the type check of the standard library
// are most of the time of a Load of a small package, and they are the same for every directory of one module: a
// Session does them once (NewSession), and a Load that has it in Options.Session takes from it the packages under its
// directory instead of loading them again. Everything after that (the SSA, the IR, the analysis) is done for each Load
// on its own, from the packages that were taken, as it is when they are loaded alone: what a directory reads does not
// depend on the other directories of the session.
//
// A Load that the session cannot stand for loads by itself, so that the answer is the same, only slower, and the session
// keeps why (TakeUnshared; the reasons are the Unshared constants).
//
// Not safe for concurrent Loads: the packages are shared, and Loads that use a Session run one after the other.
type Session struct {
	opts Options
	pkgs []*packages.Package // what the load of the session asked for, with the directory of each
	dirs []string
	// covered are the directories whose `./...` the session holds whole: the patterns of the form <dir>/..., resolved. A directory that is not
	// under one of them has packages that the session did not load, and is loaded by itself.
	covered []string
	sums    *parsedSums
	// files trims the messages of pkgs: their names start from where the session's `go list` ran.
	files projectFiles
	// unshared is why the first Load since the last TakeUnshared that loaded by itself did ("": none did).
	unshared Unshared
}

// Unshared is why a Load that had a Session loaded by itself, in words for the user.
type Unshared string

const (
	unsharedUntrusted Unshared = "the code is not trusted"
	unsharedOwnOnly   Unshared = "-own-packages-only was given"
	unsharedTests     Unshared = "-tests was given"
	unsharedNoDeps    Unshared = "-no-deps was given"
	unsharedPatterns  Unshared = "the patterns to analyse are neither . nor ./..."
	unsharedCovered   Unshared = "the patterns of the shared load are not all DIRECTORY/..."
	unsharedOutside   Unshared = "the shared load has no package there (another module, or not under its patterns)"
	unsharedReplaced  Unshared = "the rules leave out the body of a dependency"
	unsharedErrors    Unshared = "the pattern is . and a package has load errors, which the shared load would word differently"
	unsharedLinked    Unshared = "the shared load reached the directory by another path (a symbolic link), which would name packages or files differently"
)

// TakeUnshared says why a Load since the last call loaded by itself ("": every one was shared, or there was none).
func (s *Session) TakeUnshared() Unshared {
	u := s.unshared
	s.unshared = ""
	return u
}

// keep remembers why a Load loaded by itself, the first of them until TakeUnshared.
func (s *Session) keep(why Unshared) {
	if s != nil && s.unshared == "" {
		s.unshared = why
	}
}

// NewSession loads patterns in dir once. Only the options that decide what is loaded (Tests, Deps) are kept.
func NewSession(dir string, patterns []string, opts Options) (*Session, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	cfg := loadConfig(absDir, opts)
	pats := shakeOrder(cfg, patterns, opts.loadOrder())
	sums := newParsedSums()
	sums.install(cfg)
	pkgs, files, err := loadPackages(cfg, pats...)
	if err != nil {
		return nil, err
	}
	s := &Session{sums: sums, covered: coveredDirs(absDir, patterns), opts: Options{Tests: opts.Tests, Deps: opts.Deps}, pkgs: pkgs, files: files}
	for _, p := range pkgs {
		s.dirs = append(s.dirs, resolved(packageDir(p)))
	}
	return s, nil
}

// coveredDirs are the directories that patterns of the form <dir>/... (or ./...) load whole, <dir> relative to root or absolute; any other pattern covers
// nothing that can be told.
func coveredDirs(root string, patterns []string) []string {
	var out []string
	for _, p := range patterns {
		d, ok := strings.CutSuffix(p, "/...")
		if p == "..." {
			d, ok = ".", true
		}
		if !ok || strings.Contains(d, "...") {
			return nil
		}
		if !filepath.IsAbs(d) {
			d = filepath.Join(root, d)
		}
		out = append(out, resolved(d))
	}
	return out
}

// resolved is dir with its symbolic links followed (as it is when they cannot be: the load directory is compared with the directories go list names).
func resolved(dir string) string {
	if dir == "" {
		return ""
	}
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		return r
	}
	return dir
}

// packageDir is the directory of a package ("" when it has no file).
func packageDir(p *packages.Package) string {
	for _, list := range [][]string{p.GoFiles, p.CompiledGoFiles, p.IgnoredFiles, p.OtherFiles} {
		if len(list) > 0 {
			return filepath.Dir(list[0])
		}
	}
	return ""
}

// under returns the packages that the pattern ./... or . in dir would give, or why the session cannot say (see Session).
func (s *Session) under(dir string, patterns []string, opts Options) ([]*packages.Package, Unshared) {
	switch {
	case s == nil:
		return nil, ""
	case opts.GoEnv.Untrusted():
		return nil, unsharedUntrusted
	case opts.OwnOnly != nil:
		return nil, unsharedOwnOnly
	case opts.Tests != s.opts.Tests:
		return nil, unsharedTests
	case opts.Deps != s.opts.Deps:
		return nil, unsharedNoDeps
	case len(patterns) != 1 || (patterns[0] != "./..." && patterns[0] != "."):
		return nil, unsharedPatterns
	case len(s.covered) == 0:
		return nil, unsharedCovered
	}
	named := dir
	dir = resolved(dir)
	below := func(d, top string) bool { return d == top || strings.HasPrefix(d, top+string(filepath.Separator)) }
	if !slices.ContainsFunc(s.covered, func(c string) bool { return below(dir, c) }) {
		return nil, unsharedOutside
	}
	var out []*packages.Package
	for i, p := range s.pkgs {
		if d := s.dirs[i]; d != "" && (d == dir || patterns[0] == "./..." && below(d, dir)) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, unsharedOutside
	}
	if !reachedAsAlone(named, out) {
		return nil, unsharedLinked
	}
	// The messages of a load name files from where its `go list` ran, and an import cycle is told in other words than by the load of the one package.
	if patterns[0] == "." && hasErrors(out) {
		return nil, unsharedErrors
	}
	return out, ""
}

// reachedAsAlone reports whether the session reached pkgs by the paths that a load from dir reaches them by. The go command names a package, and the
// load its files, by the way to it, symbolic links not followed: by another way the rules, which match by the name, can stop matching, and the report
// names the files otherwise.
func reachedAsAlone(dir string, pkgs []*packages.Package) bool {
	top := resolved(dir)
	for _, p := range pkgs {
		at := packageDir(p)
		sub, err := filepath.Rel(top, resolved(at))
		if err != nil || at != filepath.Join(dir, sub) {
			return false
		}
	}
	return true
}

// hasErrors reports whether one of pkgs or of what they import has a load error.
func hasErrors(pkgs []*packages.Package) bool {
	found := false
	packages.Visit(pkgs, nil, func(p *packages.Package) { found = found || len(p.Errors) > 0 })
	return found
}

// replacesShared reports whether a rule that leaves out the body of a dependency (Options.ReplacedPackage) names a
// package of the dependencies of pkgs that is not the standard library: Load would let go of its syntax, and the packages are shared.
func replacesShared(pkgs []*packages.Package, absDir string, opts Options) bool {
	if !opts.Deps || opts.ReplacedPackage == nil {
		return false
	}
	initial := map[*packages.Package]bool{}
	for _, p := range pkgs {
		initial[p] = true
	}
	goroot := goRoot(absDir, opts.GoEnv)
	hit := false
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if !initial[p] && !(p.Module == nil && isStdlib(p, goroot)) && opts.ReplacedPackage(p.PkgPath) {
			hit = true
		}
	})
	return hit
}

// parsed is what the load of the session parsed, by file name.
func (s *Session) parsed() map[string]ParsedFile {
	if s == nil {
		return nil
	}
	return s.sums.snapshot()
}
