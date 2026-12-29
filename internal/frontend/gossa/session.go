package gossa

import (
	"path/filepath"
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
// A Load that the session cannot stand for loads by itself, so that the answer is the same, only slower: other
// patterns than ./..., other options (Tests), a directory with no package in the session, or a rule that
// leaves out the body of a package that is not part of the directory (the session's packages are shared, and what is let go of
// in them is let go of for every directory).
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

// coveredDirs are the directories that patterns of the form <dir>/... (or ./...) load whole; any other pattern covers nothing that can be told.
func coveredDirs(root string, patterns []string) []string {
	var out []string
	for _, p := range patterns {
		d, ok := strings.CutSuffix(p, "/...")
		if p == "..." {
			d, ok = ".", true
		}
		if !ok || strings.Contains(d, "...") || filepath.IsAbs(d) {
			return nil
		}
		out = append(out, resolved(filepath.Join(root, d)))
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

// under returns the packages that `./...` in dir would give, or nil when the session cannot say (see Session).
func (s *Session) under(dir string, patterns []string, opts Options) []*packages.Package {
	if s == nil || opts.GoEnv.Untrusted() || opts.Tests != s.opts.Tests || opts.Deps != s.opts.Deps {
		return nil
	}
	if len(patterns) != 1 || patterns[0] != "./..." {
		return nil
	}
	dir = resolved(dir)
	inside := false
	for _, c := range s.covered {
		if dir == c || strings.HasPrefix(dir, c+string(filepath.Separator)) {
			inside = true
		}
	}
	if !inside {
		return nil
	}
	var out []*packages.Package
	for i, p := range s.pkgs {
		d := s.dirs[i]
		if d != "" && (d == dir || strings.HasPrefix(d, dir+string(filepath.Separator))) {
			out = append(out, p)
		}
	}
	return out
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
