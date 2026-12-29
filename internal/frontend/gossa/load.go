// Package gossa loads Go packages and builds go/ssa programs.
//
// This is the only package (together with the Go call graph builder and
// internal/frontend/goir, the Go extractor that turns go/ssa into the neutral
// IR) that is meant to know how go/ssa is constructed. The core (taint, sg,
// sites, report) does not import it; it is the layer under the Go extractor
// (goir), the call graph builder and the command that lists implementations
// (section "Phase 2").
package gossa

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Options controls loading.
type Options struct {
	// Tests also loads _test.go files of the matched packages.
	Tests bool
	// NaiveForm builds go/ssa without lifting: local variables stay in
	// memory (Alloc, Store, Load) and there are no φ nodes of its own. This
	// is the form the neutral IR will have; the SSA is then built by
	// the core, and go/ssa's own lifting serves to check it.
	NaiveForm bool
	// WithLifted also builds the program with go/ssa's lifting, for the call
	// graph: variable type analysis is more precise on the lifted form, and
	// the call graph is the one thing that is taken from it.
	WithLifted bool
	// OnLifted, with WithLifted (which needs it), is given the lifted program as soon as it is
	// built, and its answer is kept in Program.LiftedResult; the lifted
	// program is then let go of. The lifted program is built and read first,
	// before the program of the naive form is built, so the two are never in
	// memory together.
	OnLifted func(*ssa.Program) any
	// Deps also reads the source of the dependencies that are not in the
	// standard library, so that their functions have bodies and the analysis
	// follows data through them (a function without a body is a guess).
	// The standard library keeps to the models: its bodies are large, full of
	// unsafe and assembly, and the common calls are modelled.
	Deps bool
	// OnModules, when set, is called with the modules of the loaded packages (Program.PackageModules and ModuleVersions), once,
	// before ReplacedPackage or ReplacedFunc is asked for anything: what they answer can depend on the versions of the build.
	OnModules func(packageModules, moduleVersions map[string]string) error
	// OnTypes, when set, is called with the loaded packages (their types and, through their imports, those of the
	// dependencies), after OnModules and before go/ssa is built.
	OnTypes func(pkgs []*packages.Package)
	// ReplacedPackage reports whether the models stand for the body of a dependency's package (a declaration): its syntax and type information are let go of before go/ssa is built, so the
	// package has functions without a body, as with no source. The packages that were asked for are always read.
	// It acts only with Deps. nil: none.
	ReplacedPackage func(path string) bool
	// ReplacedFunc reports whether a function of a dependency (by FuncID) is one of a declared package. The wrappers
	// that go/ssa makes for a type of the package in another package have a body of their own and carry the ID of
	// the package: they are left out of Funcs too, as dropReplacedBodies leaves them out of the IR.
	ReplacedFunc func(id string) bool
	// OwnOnly, when set, leaves out the body of every dependency that it does not allow, as ReplacedPackage does for the
	// ones it names (which win). It acts only with Deps. Their import paths are Program.DepsNotRead.
	OwnOnly *OwnOnly
	// DepDirs are directories (relative to the load directory, or absolute) whose packages are read as dependencies
	// although they belong to the project by the rules of the project (a module that a replace points to by a directory, a
	// package of the main module). The packages that the patterns name are not left out.
	DepDirs []string
	// Context, when set, ends the load once it ended: the programs that the load runs are killed, and Load and the
	// conversion of the program (goir.Extract) return its error. A package in hand is finished first.
	Context context.Context
	// Session shares the load of many directories (see Session); nil loads this one alone.
	Session *Session
	// HashParsed records the hash and size of every Go file the load parses (Program.ParsedFiles), for the key of a
	// graph file. It costs a hash of every file on each load, so only a caller that makes a key asks for it. A Session
	// records what it parses whatever this says.
	HashParsed bool
	// GoEnv is the environment of the go commands of the load. An untrusted one turns cgo off: the files that use it are
	// then recorded as unread.
	GoEnv goenv.Env
}

// LoadError records something rivus could not see. It maps to the
// missing_source terminal kind.
type LoadError = ir.LoadError

// Program is a loaded and built Go program.
type Program struct {
	// ctx is Options.Context of the load (nil: none). Not a func field holding a method value: that makes the summaries
	// of rivus's analysis of itself six times as large.
	ctx     context.Context
	Dir     string
	Fset    *token.FileSet
	SSA     *ssa.Program
	Initial []*packages.Package
	// PkgPaths are the import paths of Initial (which ReleaseSSA lets go of).
	PkgPaths []string
	// TargetFiles is the number of Go files of the packages that were asked for (not their dependencies); with Options.Tests
	// the files of the tests are in it. 0 means there was nothing to read: no package matched, or the packages hold no
	// file that the options and the build constraints let in.
	TargetFiles int

	// instances are the instances of each generic type that the functions are methods of, by their names (addInstance).
	instances map[*types.TypeName]map[string]types.Type
	// Funcs lists every function that has a body, sorted by FuncID.
	Funcs []*ssa.Function
	// Own reports whether a function belongs to one of the loaded packages
	// (as opposed to a dependency or a synthetic wrapper).
	Own map[*ssa.Function]bool

	LoadErrors []LoadError

	// TestFilesSkipped is the number of _test.go files in the directories of the loaded packages that
	// were not read, because Options.Tests did not ask for them.
	TestFilesSkipped int
	// IgnoredFiles are the files of the loaded packages that the build constraints leave out of this configuration (up
	// to 5 names in IgnoredFileNames): code that is not in the analysis, and is not a test.
	IgnoredFiles     int
	IgnoredFileNames []string

	// Inputs is what the load read: the files of the packages (the standard
	// library and the dependencies included), the go.mod files of their modules,
	// and the directories of the modules that are not in the module cache.
	Inputs Inputs

	// ParsedFiles is the content (hash and size) of the Go files the load parsed, by absolute name, as it read them: what the
	// analysis saw of those files, which a file that changes later does not alter. Not every file of Inputs is in it (the files
	// the load did not parse: other languages' files, embedded files, the packages read from export data).
	ParsedFiles map[string]ParsedFile

	// ModuleVersions are the versions of the modules that the program uses, by module path (from go.mod and go.sum, as `go list`
	// says): the version the build is made with. A module that has no version is left out: the main module, a replacement by a
	// directory, a replacement by another module.
	ModuleVersions map[string]string

	// PackageModules is the module path of every package that the program has from a module that is not the main one (the
	// modules that go.work lists are main ones), by import path. The module path is the
	// one the package was required as, also when a replace puts other code in its place. Which library a package is of.
	PackageModules map[string]string

	// MainModule is the module path of the main module ("" when there is no go.mod), and GoVersions the go line of every loaded module that has
	// one, by module path (the dependencies too): the Go language that the code was written for.
	MainModule string
	GoVersions map[string]string

	// OwnPkgs are the packages that were loaded from source, as opposed to
	// their dependencies.
	OwnPkgs []*ssa.Package

	// ModulesNotIncluded are the modules under the directory that were left out (ModulesNotIncluded). Load does not fill
	// it: the caller that has to tell it does.
	ModulesNotIncluded []ir.ModuleNotIncluded

	// NothingBuilt says that packages were loaded and none of those that have a file was built.
	NothingBuilt bool

	// LiftedResult is what Options.OnLifted answered.
	LiftedResult any

	// BodiesNotRead is, per package whose body Options.ReplacedPackage said the models replace, how many functions
	// and methods it declares that were left without a body.
	BodiesNotRead map[string]int
	// DepsNotRead are the import paths of the dependencies that Options.OwnOnly left out, sorted.
	DepsNotRead []string

	mu      sync.Mutex           // guards sources and byRel, which fill as they are asked for
	files   map[string]*ast.File // absolute file name -> syntax
	sources map[string][]byte
	byRel   map[string][]*token.File
	byID    map[string]*ssa.Function
}

// Inputs lists the files the Go load read, as absolute paths.
type Inputs struct {
	// Files are the Go files of every package (also those that build
	// constraints left out, which a change of the constraint would bring in),
	// the files of other languages that go with them, and the embedded files.
	Files []string
	// GoMods are the go.mod files of the modules of the packages.
	GoMods []string
	// ModuleDirs are the directories of the modules whose code can change under
	// the user's hands: the modules of the main program, and the replacements
	// that are a directory. The module cache (read only) is not one of them.
	ModuleDirs []string
	// EmbedRoots are the directories that //go:embed patterns name or match, outside the module cache: all of their tree is
	// embedded, the hidden files only of those that begin with EmbedAll.
	EmbedRoots []string
}

// collectInputs lists what the loaded packages read.
func collectInputs(pkgs []*packages.Package) Inputs {
	files, mods, dirs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, list := range [][]string{pkg.GoFiles, pkg.CompiledGoFiles, pkg.OtherFiles, pkg.EmbedFiles, pkg.IgnoredFiles} {
			for _, f := range list {
				files[f] = true
			}
		}
		if m := pkg.Module; m != nil {
			if m.GoMod != "" {
				mods[m.GoMod] = true
			}
			if m.Main && m.Dir != "" {
				dirs[m.Dir] = true
			}
			if r := m.Replace; r != nil && r.Dir != "" {
				dirs[r.Dir] = true
				if r.GoMod != "" {
					mods[r.GoMod] = true
				}
			}
		}
	})
	keys := func(m map[string]bool) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	return Inputs{Files: keys(files), GoMods: keys(mods), ModuleDirs: keys(dirs), EmbedRoots: embedRoots(pkgs)}
}

// projectPackages returns the import paths of the loaded packages (the packages asked for and everything they import)
// that belong to the project: the packages asked for, the packages of the main module(s) of the program (go
// list marks a module as main when it is the module of the directory, and every module that a go.work lists), and the
// packages of a module that a replace directive points to by a directory (a monorepo that links its modules so; a
// replace to a version, which is a module of the module cache, is a dependency). depDirs name directories whose
// packages are read as dependencies all the same (a third-party copy that is put in place by a replace, a skeleton): the
// packages that were asked for are not left out by them.
func projectPackages(dir string, pkgs []*packages.Package, depDirs []string) map[string]bool {
	inDepDir := DepDirFilter(dir, depDirs)
	out := map[string]bool{}
	for _, pkg := range pkgs {
		out[pkg.PkgPath] = true
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if out[pkg.PkgPath] || !ProjectModule(pkg.Module) {
			return
		}
		if len(pkg.GoFiles) > 0 && inDepDir(filepath.Dir(pkg.GoFiles[0])) {
			return
		}
		out[pkg.PkgPath] = true
	})
	return out
}

// ProjectModule is whether the packages of module m belong to the project: m is a main module, or a replace
// directive points it to a directory. It is the one place that decides this, for the load and for -dep-depth.
func ProjectModule(m *packages.Module) bool {
	if m == nil {
		return false
	}
	return m.Main || (m.Replace != nil && m.Replace.Version == "" && m.Replace.Dir != "")
}

// DepDirFilter returns whether a package directory is under one of depDirs (relative ones are taken from dir): those
// packages are read as dependencies although they would be the project.
func DepDirFilter(dir string, depDirs []string) func(pkgDir string) bool {
	var under []string
	for _, d := range depDirs {
		if !filepath.IsAbs(d) {
			d = filepath.Join(dir, d)
		}
		if r, err := filepath.EvalSymlinks(d); err == nil {
			d = r
		}
		under = append(under, filepath.Clean(d))
	}
	return func(f string) bool {
		if len(under) == 0 || f == "" {
			return false
		}
		if r, err := filepath.EvalSymlinks(f); err == nil {
			f = r
		}
		for _, u := range under {
			if f == u || strings.HasPrefix(f, u+string(filepath.Separator)) {
				return true
			}
		}
		return false
	}
}

// loadConfig is the configuration of the load of packages.
func loadConfig(absDir string, opts Options) *packages.Config {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedTypes | packages.NeedTypesSizes |
			packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedModule |
			packages.NeedEmbedFiles | packages.NeedEmbedPatterns,
		Dir:   absDir,
		Tests: opts.Tests,

		Context: opts.Context,
		Env:     opts.GoEnv.Environ(),
	}
	if opts.Deps {
		cfg.Mode |= packages.NeedDeps
	}
	return cfg
}

// Rel names a file as the output does: relative to the load directory when it is inside it.
func (p *Program) Rel(name string) string { return p.rel(name) }

// Load loads the packages matching patterns relative to dir.
//
// Load errors in individual packages do not fail the whole load: the
// remaining packages are analysed and the problems are recorded in
// Program.LoadErrors.
func Load(dir string, patterns []string, opts Options) (*Program, error) {
	if opts.WithLifted && opts.OnLifted == nil {
		return nil, errors.New("gossa: WithLifted needs OnLifted")
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var pkgs []*packages.Package
	// shared: the packages are the session's, so what Load lets go of after the build (below) stays
	shared := false
	var files projectFiles
	sums := newParsedSums()
	told := false
	tell := func(pkgs []*packages.Package) error {
		if opts.OnModules == nil || told {
			return nil
		}
		told = true
		return opts.OnModules(packageModules(pkgs), moduleVersions(pkgs))
	}
	var sub []*packages.Package
	if opts.OwnOnly == nil {
		sub = opts.Session.under(absDir, patterns, opts)
	}
	if len(sub) > 0 {
		// the packages of the session are the same modules as a load of its own would have
		if err := tell(sub); err != nil {
			return nil, err
		}
	}
	if len(sub) > 0 && !replacesShared(sub, absDir, opts) {
		pkgs, files, shared = sub, opts.Session.files, true
	} else {
		cfg := loadConfig(absDir, opts)
		pats := shakeOrder(cfg, patterns)
		if opts.HashParsed {
			sums.install(cfg)
		}
		pkgs, files, err = loadPackages(cfg, pats...)
		if err != nil {
			return nil, fmt.Errorf("load packages: %w", err)
		}
	}
	if err := opts.ended(); err != nil {
		return nil, err
	}
	if err := tell(pkgs); err != nil {
		return nil, err
	}
	if opts.OnTypes != nil {
		opts.OnTypes(pkgs)
	}
	shakePackages(pkgs)

	p := &Program{
		Dir:     absDir,
		Initial: pkgs,
		ctx:     opts.Context,
		Own:     map[*ssa.Function]bool{},
		files:   map[string]*ast.File{},
		sources: map[string][]byte{},
	}
	for _, pkg := range pkgs {
		p.PkgPaths = append(p.PkgPaths, pkg.PkgPath)
		n := len(pkg.GoFiles)
		if len(pkg.CompiledGoFiles) > n {
			n = len(pkg.CompiledGoFiles)
		}
		p.TargetFiles += n
	}
	p.Inputs = collectInputs(pkgs)
	p.ParsedFiles = sums.snapshot()
	if shared {
		// the packages are the session's: what it parsed is what these were made of
		p.ParsedFiles = opts.Session.parsed()
	}
	p.ModuleVersions = moduleVersions(pkgs)
	p.PackageModules = packageModules(pkgs)
	p.MainModule, p.GoVersions = goVersions(pkgs)
	if !opts.Tests {
		p.TestFilesSkipped = countTestFiles(pkgs)
	}
	// the files that the build constraints leave out of the packages that were asked for (not the dependencies: their
	// constraints are the library's own), by the path under the directory when there is one
	p.countIgnored(nil)
	seenErr := map[string]bool{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, e := range pkg.Errors {
			e.Msg = files.trim(e.Msg)
			key := pkg.PkgPath + "\x00" + e.Error()
			if seenErr[key] {
				continue
			}
			seenErr[key] = true
			p.LoadErrors = append(p.LoadErrors, LoadError{Package: pkg.PkgPath, Message: e.Error()})
		}
	})

	// With dependencies read from source, the standard library is not built: the models stand for it.
	// It is told by where it is (GOROOT), not by having no module: a package that is outside a module
	// (a file named on the command line, GOPATH mode) has none either, and it is the code to analyse.
	var skip map[string]bool
	if opts.Deps {
		skip = map[string]bool{}
		initial := map[*packages.Package]bool{}
		for _, pkg := range pkgs {
			initial[pkg] = true
		}
		goroot := goRoot(absDir, opts.GoEnv)
		packages.Visit(pkgs, nil, func(pkg *packages.Package) {
			if pkg.Module == nil && !initial[pkg] && isStdlib(pkg, goroot) {
				skip[pkg.PkgPath] = true
			}
		})
	}
	var mode ssa.BuilderMode = ssa.InstantiateGenerics
	if opts.NaiveForm {
		mode |= ssa.NaiveForm
	}
	// The project is the packages asked for and every package of the same main module(s)
	projectPkgs := projectPackages(absDir, pkgs, opts.DepDirs)
	mk := ssautil.Packages
	var leftOut map[string]bool
	if opts.Deps {
		mk = ssautil.AllPackages
		if opts.OwnOnly != nil {
			if leftOut, err = opts.OwnOnly.leftOut(absDir, pkgs, opts.DepDirs, opts.GoEnv); err != nil {
				return nil, err
			}
			for path := range leftOut {
				delete(projectPkgs, path)
				if opts.ReplacedPackage == nil || !opts.ReplacedPackage(path) {
					p.DepsNotRead = append(p.DepsNotRead, path)
				}
			}
			sort.Strings(p.DepsNotRead)
			packages.Visit(pkgs, nil, func(pkg *packages.Package) {
				if leftOut[pkg.PkgPath] {
					pkg.Syntax, pkg.TypesInfo = nil, nil
				}
			})
		}
		if opts.ReplacedPackage != nil {
			initial := map[*packages.Package]bool{}
			for _, pkg := range pkgs {
				initial[pkg] = true
			}
			packages.Visit(pkgs, nil, func(pkg *packages.Package) {
				if !initial[pkg] && !skip[pkg.PkgPath] && opts.ReplacedPackage(pkg.PkgPath) {
					pkg.Syntax, pkg.TypesInfo = nil, nil
				}
			})
		}
	}
	prog, ssaPkgs := mk(pkgs, mode)
	p.SSA = prog
	p.addUnread(pkgs, ssaPkgs, files)
	if opts.GoEnv.Untrusted() {
		initial := map[*packages.Package]bool{}
		for _, pkg := range pkgs {
			initial[pkg] = true
		}
		goroot := goRoot(absDir, opts.GoEnv)
		ctx := opts.Context
		if ctx == nil {
			ctx = context.Background()
		}
		dropped, err := droppedByCgoOff(ctx, opts.GoEnv, absDir, patterns, pkgs)
		if err != nil {
			return nil, err
		}
		for _, pkg := range dropped {
			initial[pkg] = true
		}
		cgo := p.addCgoUnread(append(dropped, pkgs...), opts.GoEnv, opts.Tests, func(pkg *packages.Package) bool {
			if initial[pkg] {
				return false
			}
			// the standard library, and the dependencies that are not read for another reason
			return !opts.Deps || pkg.Module == nil && isStdlib(pkg, goroot) || leftOut[pkg.PkgPath] ||
				opts.ReplacedPackage != nil && opts.ReplacedPackage(pkg.PkgPath)
		})
		p.countIgnored(cgo)
	}
	if len(pkgs) > 0 {
		p.Fset = pkgs[0].Fset
	} else {
		p.Fset = token.NewFileSet()
	}
	for _, pkg := range pkgs {
		for i, f := range pkg.Syntax {
			if i < len(pkg.CompiledGoFiles) {
				p.files[pkg.CompiledGoFiles[i]] = f
			}
		}
	}
	progs := []*ssa.Program{prog}
	if opts.WithLifted && opts.OnLifted != nil {
		// The lifted program is built and read before the program of the
		// naive form is: what is taken from it is small, and it is gone
		// before the other grows.
		lifted, _ := mk(pkgs, ssa.InstantiateGenerics)
		if err := buildInOrder(opts, []*ssa.Program{lifted}, skip, nil); err != nil {
			return nil, err
		}
		p.LiftedResult = opts.OnLifted(lifted)
	}
	// The syntax and the type information of a dependency are of no use once
	// its package is built (go/ssa keeps what it needs): letting go of them
	// package by package keeps the peak low.
	deps := map[string]*packages.Package{}
	if opts.Deps {
		initial := map[*packages.Package]bool{}
		for _, pkg := range pkgs {
			initial[pkg] = true
		}
		packages.Visit(pkgs, nil, func(pkg *packages.Package) {
			if !initial[pkg] {
				deps[pkg.PkgPath] = pkg
			}
		})
	}
	err = buildInOrder(opts, progs, skip, func(path string) {
		if pkg := deps[path]; pkg != nil && !shared {
			pkg.Syntax, pkg.TypesInfo = nil, nil
		}
	})
	if err != nil {
		return nil, err
	}

	own := map[*ssa.Package]bool{}
	for _, sp := range ssaPkgs {
		if sp != nil {
			own[sp] = true
			p.OwnPkgs = append(p.OwnPkgs, sp)
		}
	}
	// the packages asked for: a function of theirs with no body is not one that was left out
	asked := maps.Clone(own)
	// the other packages of the project that were loaded (the pattern only narrows what is asked for)
	// (AllPackages walks a map: in the order of the paths, so that nothing depends on it)
	all := prog.AllPackages()
	sort.Slice(all, func(i, j int) bool { return all[i].Pkg.Path() < all[j].Pkg.Path() })
	for _, sp := range all {
		if sp != nil && !own[sp] && projectPkgs[sp.Pkg.Path()] {
			own[sp] = true
			p.OwnPkgs = append(p.OwnPkgs, sp)
		}
	}
	for fn := range allFunctions(prog) {
		p.addInstance(fn)
		if len(fn.Blocks) == 0 {
			// a declared function of a package that was not read: the count that the report says
			if opts.Deps && opts.ReplacedFunc != nil && fn.Object() != nil && (fn.Synthetic == "" || fn.Synthetic == noSyntax || fn.Synthetic == noSyntaxOld) && fn.Origin() == nil {
				if pkg := ownerPkg(fn); pkg != nil && !asked[pkg] && !skip[pkg.Pkg.Path()] && opts.ReplacedPackage != nil && opts.ReplacedPackage(pkg.Pkg.Path()) {
					if p.BodiesNotRead == nil {
						p.BodiesNotRead = map[string]int{}
					}
					p.BodiesNotRead[pkg.Pkg.Path()]++
				}
			}
			continue
		}
		isOwn := false
		if pkg := ownerPkg(fn); pkg != nil && own[pkg] {
			isOwn = true
		}
		// the wrappers that go/ssa makes elsewhere for a type of a package that was not read have a body of their own
		if !isOwn && opts.Deps && (opts.ReplacedFunc != nil && opts.ReplacedFunc(FuncID(fn)) || leftOut[model.UnitOf(FuncID(fn))]) {
			continue
		}
		p.Funcs = append(p.Funcs, fn)
		if isOwn {
			p.Own[fn] = true
		}
	}
	// Functions of one name can be several (a wrapper made once for each
	// package that needs it, a generic function and its instances): the
	// order among them must not depend on the order go/ssa made them in, so
	// the bigger body comes first, and then the position.
	size := func(fn *ssa.Function) (blocks, instrs int) {
		for _, b := range fn.Blocks {
			instrs += len(b.Instrs)
		}
		return len(fn.Blocks), instrs
	}
	sort.Slice(p.Funcs, func(i, j int) bool {
		a, b := p.Funcs[i], p.Funcs[j]
		if ia, ib := FuncID(a), FuncID(b); ia != ib {
			return ia < ib
		}
		ab, ai := size(a)
		bb, bi := size(b)
		if ab != bb {
			return ab > bb
		}
		if ai != bi {
			return ai > bi
		}
		// by the place in the file, not by token.Pos (which depends on the order the files were read into the file set)
		if pa, pb := p.Position(a.Pos()), p.Position(b.Pos()); pa != pb {
			if pa.File != pb.File {
				return pa.File < pb.File
			}
			return pa.Offset < pb.Offset
		}
		// an instance of a generic function after the function itself, then
		// by what each is made of
		if (a.Origin() == nil) != (b.Origin() == nil) {
			return a.Origin() == nil
		}
		if sa, sb := a.Signature.String(), b.Signature.String(); sa != sb {
			return sa < sb
		}
		if len(a.Locals) != len(b.Locals) {
			return len(a.Locals) > len(b.Locals)
		}
		return len(a.AnonFuncs) > len(b.AnonFuncs)
	})
	return p, nil
}

// noSyntax is what go/ssa says (Function.Synthetic) of a declared function that it was given no syntax for.
const (
	noSyntax    = "from type information"
	noSyntaxOld = "loaded from gc object file" // the older word for it
)

// FuncID returns the stable identifier of a function: its fully qualified
// name, e.g. "example.com/m/pkg.(*T).Method" or "example.com/m/pkg.F$1" for
// an anonymous function.
func FuncID(fn *ssa.Function) string { return fn.String() }

// Position is a source position relative to the load directory.
type Position = ir.Position

// Position converts a token.Pos.
func (p *Program) Position(pos token.Pos) Position {
	if !pos.IsValid() {
		return Position{}
	}
	tp := p.Fset.Position(pos)
	return Position{File: p.rel(tp.Filename), Line: tp.Line, Column: tp.Column, Offset: tp.Offset}
}

func (p *Program) rel(name string) string {
	if r, err := filepath.Rel(p.Dir, name); err == nil && !strings.HasPrefix(r, "..") {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(name)
}

func (p *Program) source(name string) []byte {
	// the analysis asks for the text of the code from several goroutines
	p.mu.Lock()
	defer p.mu.Unlock()
	if b, ok := p.sources[name]; ok {
		return b
	}
	b, _ := os.ReadFile(name)
	p.sources[name] = b
	return b
}

// File returns the syntax tree of the file containing pos, if it was loaded
// from source.
func (p *Program) File(pos token.Pos) *ast.File {
	if !pos.IsValid() {
		return nil
	}
	tf := p.Fset.File(pos)
	if tf == nil {
		return nil
	}
	return p.files[tf.Name()]
}

// ReleaseSSA lets go of the go/ssa programs (and what hangs on them), which
// are large, once the IR has been made and the texts have been taken. What
// is left is what the text of the code and the output need: the syntax, the
// positions, the loading errors.
func (p *Program) ReleaseSSA() {
	p.SSA, p.LiftedResult = nil, nil
	p.Funcs, p.Own, p.OwnPkgs, p.instances = nil, nil, nil, nil
	// the loaded packages carry the types and the syntax of every dependency
	p.Initial = nil
	// the loaded packages carry the types and the syntax of every dependency
	p.byID = nil
}

// TokenPos is the inverse of Position: the token.Pos of a byte offset in a
// file given by the name Position uses. It returns token.NoPos for a file it
// does not know.
func (p *Program) TokenPos(file string, offset int) token.Pos {
	return p.TokenPosAt(file, offset, 0)
}

// TokenPosAt is TokenPos for a position whose line is known. The name that Position gives is the one
// after the `//line` directives (and cgo's: the file that is compiled is a generated one, which says by
// directives where it came from), while the offset is of the file that was read: so a name can be
// that of several files, and the line tells which.
func (p *Program) TokenPosAt(file string, offset, line int) token.Pos {
	if file == "" {
		return token.NoPos
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.byRel == nil {
		p.byRel = map[string][]*token.File{}
		add := func(name string, f *token.File) {
			for _, g := range p.byRel[name] {
				if g == f {
					return
				}
			}
			p.byRel[name] = append(p.byRel[name], f)
		}
		p.Fset.Iterate(func(f *token.File) bool {
			real := p.rel(f.Name())
			add(real, f)
			// the names that line directives give to the lines of the file
			last := ""
			for l := 1; l <= f.LineCount(); l++ {
				if adj := f.PositionFor(f.LineStart(l), true).Filename; adj != last {
					last = adj
					if r := p.rel(adj); r != real {
						add(r, f)
					}
				}
			}
			return true
		})
		for _, fs := range p.byRel {
			sort.Slice(fs, func(i, j int) bool { return fs[i].Name() < fs[j].Name() })
		}
	}
	var fallback token.Pos
	for _, f := range p.byRel[file] {
		if offset < 0 || offset > f.Size() {
			continue
		}
		pos := f.Pos(offset)
		if line <= 0 || f.PositionFor(pos, true).Line == line {
			return pos
		}
		if fallback == token.NoPos {
			fallback = pos
		}
	}
	return fallback
}

// FuncByID finds a function by its FuncID.
func (p *Program) FuncByID(id string) *ssa.Function {
	if p.byID == nil {
		p.byID = map[string]*ssa.Function{}
		for _, fn := range p.Funcs {
			p.byID[FuncID(fn)] = fn
		}
	}
	return p.byID[id]
}

// buildInOrder builds every package, one after the other, in the order of
// their paths. Program.Build builds them at the same time, and what it makes
// on demand (the instances of generic functions, the wrappers of methods)
// then depends on which package got there first: the same code would not give
// the same IR twice.
func buildInOrder(opts Options, progs []*ssa.Program, skip map[string]bool, built func(path string)) error {
	pkgs := progs[0].AllPackages()
	sort.SliceStable(pkgs, func(i, j int) bool { return pkgs[i].Pkg.Path() < pkgs[j].Pkg.Path() })
	for _, pkg := range pkgs {
		path := pkg.Pkg.Path()
		if skip[path] {
			continue
		}
		if err := opts.ended(); err != nil {
			return err
		}
		pkg.Build()
		for _, prog := range progs[1:] {
			if q := prog.Package(pkg.Pkg); q != nil {
				q.Build()
			}
		}
		if built != nil {
			built(path)
		}
	}
	return nil
}

// ended is the error of Options.Context once it ended (nil without one).
func (o Options) ended() error {
	if o.Context == nil {
		return nil
	}
	return o.Context.Err()
}

// ownerPkg is the package whose code a function is. go/ssa makes the instance of a generic function or
// of a generic type's method, and the wrappers ($bound, $thunk), without a package: the instance is the
// code of the function it is made from, and a wrapper is the code of the method it wraps, so a sink
// inside either is the program's own.
func ownerPkg(fn *ssa.Function) *ssa.Package {
	if fn.Pkg != nil {
		return fn.Pkg
	}
	if o := fn.Origin(); o != nil {
		return ownerPkg(o)
	}
	if fn.Synthetic != "" {
		if obj := fn.Object(); obj != nil && obj.Pkg() != nil {
			if pkg := fn.Prog.ImportedPackage(obj.Pkg().Path()); pkg != nil {
				return pkg
			}
		}
	}
	return nil
}

// countIgnored counts the files that the build constraints leave out of the packages that were asked for, but not those
// of told, which are reported another way.
func (p *Program) countIgnored(told map[string]bool) {
	p.IgnoredFiles, p.IgnoredFileNames = 0, nil
	for _, pkg := range p.Initial {
		for _, f := range pkg.IgnoredFiles {
			if told[f] {
				continue
			}
			p.IgnoredFiles++
			if len(p.IgnoredFileNames) < 5 {
				name := f
				if rel, err := filepath.Rel(p.Dir, f); err == nil && !strings.HasPrefix(rel, "..") {
					name = filepath.ToSlash(rel)
				}
				p.IgnoredFileNames = append(p.IgnoredFileNames, name)
			}
		}
	}
}

// goRoot is the GOROOT of the go command that loads the packages.
func goRoot(dir string, env goenv.Env) string {
	cmd := env.Command(context.Background(), dir, "env", "GOROOT")
	if out, err := cmd.Output(); err == nil {
		if r := strings.TrimSpace(string(out)); r != "" {
			return filepath.Join(r, "src") + string(filepath.Separator)
		}
	}
	//lint:ignore SA1019 runtime.GOROOT is the toolchain this program was built with, which is the one whose source is read here; it is only deprecated for a binary moved to another machine
	return filepath.Join(runtime.GOROOT(), "src") + string(filepath.Separator)
}

// isStdlib: a package without a module that is in GOROOT (or has no Go file at all, as unsafe has not).
func isStdlib(pkg *packages.Package, gorootSrc string) bool {
	if len(pkg.GoFiles) == 0 && len(pkg.CompiledGoFiles) == 0 {
		return true
	}
	for _, f := range append(append([]string(nil), pkg.GoFiles...), pkg.CompiledGoFiles...) {
		if strings.HasPrefix(f, gorootSrc) {
			return true
		}
	}
	return false
}

// countTestFiles counts the _test.go files in the directories of the packages: what a load without
// Tests leaves out.
func countTestFiles(pkgs []*packages.Package) int {
	dirs := map[string]bool{}
	for _, pkg := range pkgs {
		for _, f := range pkg.GoFiles {
			dirs[filepath.Dir(f)] = true
		}
	}
	n := 0
	for d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.go") {
				n++
			}
		}
	}
	return n
}

// packageModules is the module of each package that the packages import, the main module's own left out.
func packageModules(pkgs []*packages.Package) map[string]string {
	out := map[string]string{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if m := pkg.Module; m != nil && !m.Main {
			out[pkg.PkgPath] = m.Path
		}
	})
	return out
}

// moduleVersions are the versions of the modules of the packages and of what they import.
func moduleVersions(pkgs []*packages.Package) map[string]string {
	out := map[string]string{}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		m := pkg.Module
		if m == nil || m.Main {
			return
		}
		v := m.Version
		if r := m.Replace; r != nil {
			// a replacement by a module of the same path at a version says the version; a directory, or another module's code, does not
			if r.Path != m.Path || r.Version == "" {
				return
			}
			v = r.Version
		}
		if v != "" {
			out[m.Path] = v
		}
	})
	return out
}

// allFunctions is ssautil.AllFunctions, closed: the functions that have a
// body are the same whatever order they are looked at in.
//
// Asking Origin of a function inside an instance of a generic function (for
// example sync.OnceValues[string, error]$1$1) makes, late, the body of the
// generic function, and that makes the bodies of the methods it calls (the
// methods of sync.Pool, RWMutex). So a loop over a map of functions that
// calls Origin (ownerPkg does) saw a function without a body when it came
// before, and with one when it came after: the functions given to the
// engine changed from run to run (40781 to 40791 for memos), by about 150 to
// 200 functions of the standard library. This asks Origin of all functions
// and takes the set again, until the number of functions that have a body and
// the number of all the functions do not change ((ii): the same set whatever the order and the
// machine).
//
// The standard library is in skip, "its bodies are not read", but this is
// what happens in fact: go/ssa makes late the bodies of generic instances and
// of the methods of types, so some functions of the standard library are
// analyzed. Whether summary should show it is to be decided later.
func allFunctions(prog *ssa.Program) map[*ssa.Function]bool {
	count := func(m map[*ssa.Function]bool) int {
		n := 0
		for fn := range m {
			if len(fn.Blocks) > 0 {
				n++
			}
		}
		return n
	}
	fns := ssautil.AllFunctions(prog)
	n, total := count(fns), len(fns)
	for {
		for fn := range fns {
			fn.Origin()
		}
		fns = ssautil.AllFunctions(prog)
		// both the functions with a body and all the functions must stop growing: a new function
		// without a body has not had Origin asked yet, and the loop of Load would be the first to ask
		m, t := count(fns), len(fns)
		if m == n && t == total {
			return fns
		}
		n, total = m, t
	}
}

// Ended is the error of the Context that the program was loaded with, once it ended.
func (p *Program) Ended() error {
	if p.ctx == nil {
		return nil
	}
	return p.ctx.Err()
}
