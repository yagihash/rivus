package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"go/types"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/yagihash/rivus/internal/extractstats"
	"github.com/yagihash/rivus/internal/frontend/accept"
	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irspill"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sigcheck"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/vcs"
	"golang.org/x/tools/go/packages"
)

// multiFlag collects a repeatable string flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// common holds the flags shared by the commands that analyse code.
type common struct {
	dir string
	// hashParsed has the load hash the Go files it parses, for the key of a graph file (set by graphIndexer)
	hashParsed bool
	// session shares the load of the Go packages with the other directories of a batch (nil: this one is loaded alone)
	session *gossa.Session
	// dirSet is whether -C was given. The IR of -ir does not come from the
	// current directory, so the directory names no revision unless it is asked.
	dirSet bool
	// rules are the -rules values: rule files, and `builtin:NAME` for a pack (ruleFiles and packRefs split them).
	rules multiFlag
	// rulesExclude are the packs that are not loaded (`builtin:NAME`).
	rulesExclude multiFlag
	noBuiltin    bool
	// noBuiltinSS leaves out the sources and the sinks of the built-in rules; the other sections (propagators, sanitizers and
	// so on) are read. -no-builtin-rules, which leaves out all of them, wins.
	noBuiltinSS bool
	// noProject leaves out the rules found in the analysed directory.
	noProject bool
	tests     bool
	// noDeps leaves out the source of the dependencies (the default reads it, the standard library excepted).
	noDeps bool
	// ownPackagesOnly leaves the dependencies out, and readDep names the ones that are read all the same (readdep.go).
	ownPackagesOnly bool
	readDep         multiFlag
	// deterministic leaves out the rules decided by an LLM.
	deterministic bool
	// allowDepsUnder: directories outside the project whose packages may be read (Dart: as dependencies; Go and Rust:
	// with -own-packages-only).
	allowDepsUnder multiFlag
	// readDepsOf are the names of -read-dep by the language that is told them (checkOwnPackages).
	readDepsOf map[string][]string
	// depDirs: directories whose Go packages are read as dependencies, although a replace or the module makes them the project.
	depDirs multiFlag
	// bodyReplaced are packages whose body the analysis does not read, besides the ones the rule files declare.
	bodyReplaced multiFlag
	// depLimit leaves out the body of the Go dependencies this many imports or more from the project (0: none).
	depLimit int
	// readDeclared reads the bodies of the packages that are declared (the declarations of the rule files and of
	// -body-replaced are left out): the run that a declaration is checked against.
	readDeclared bool
	// dropAfterRead leaves the declared packages to the filter of the IR (dropReplacedBodies) alone: the extractors read
	// them, as they did before the extractors were told not to read them.
	dropAfterRead bool
	// extractorBodyReplaced are the packages the extractors of Dart and Rust are told not to read (loadLangs sets it).
	extractorBodyReplaced []string
	// extractorBodyRowed are the Dart packages whose extractor reads the bodies for the rows to decide (readUnmodeled).
	extractorBodyRowed []string
	// rowSignatures are the signatures of rows that the Dart extractor holds against the program, and rowMismatches the ones
	// it found to be for another type (rowsignatures.go).
	rowSignatures []model.RowSignature
	rowMismatches map[model.RowSignature]bool
	// allPacks loads every pack, whatever the dependencies say (`models versions` lists the records of all of them).
	allPacks bool
	// packSummary is what loadRules decided about the packs (nil: nothing to say); summary.packs of the result.
	packSummary *packs.Summary
	// declIgnored is how many declarations readDeclared left out (loadRules sets it).
	declIgnored int
	// extractor, if set, makes the IR of the Go code in place of goir.Extract (a test sets it: extractor.go). No flag.
	extractor *accept.Extractor
	// irSpill keeps the functions of the IR in a file and reads them when a reader asks for them. It is on:
	// a test sets it off to compare with the IR in memory. No flag and no variable: the result is the same.
	irSpill bool
	// memStop is -stop-memory of the run that is going on (nil: none)
	memStop *memoryStop
	// replacing decides the replacement packs of the reading under way (packsreplace.go); nil: there is nothing to decide.
	replacing *replacing
	// readUnmodeled reads the bodies of the Go and Dart functions that no row stands for, in the packages that a shipped
	// declaration names (model.Rules.ReadUnmodeled). No flag sets it.
	readUnmodeled bool
}

func (c *common) register(fs *flag.FlagSet) {
	c.dir = "."
	c.irSpill = true
	fs.Func("C", "directory to analyse from (default \".\")", func(v string) error {
		c.dir, c.dirSet = v, true
		return nil
	})
	fs.Var(&c.rules, "rules", "additional rule file (repeatable)")
	fs.Var(&c.rulesExclude, "rules-exclude", "builtin:NAME: do not load this pack, which rivus loads when the program that it reads uses its library, the code of the dependencies that were read included (repeatable). `-rules builtin:NAME` loads a pack even when the program does not")
	fs.BoolVar(&c.noBuiltin, "no-builtin-rules", false, "do not load the built-in rules, nor the packs that are loaded because the program uses their library; a pack named with `-rules builtin:NAME` is still loaded")
	fs.BoolVar(&c.noBuiltinSS, "no-builtin-sources-sinks", false, "do not load the sources and the sinks of the built-in rules, so that only the ones of your own rule files are checked; the other sections of the built-in rules (propagators, sanitizers and so on) are still read. Without the sinks, -categories knows only the categories of your sinks; the built-in sanitizers drop the labels of the built-in sources (user_input and so on), so a source of yours with another label needs a sanitizer of yours. -no-builtin-rules, if given too, wins")
	fs.BoolVar(&c.noProject, "no-project-rules", false, "do not load the rules found in <dir>/.rivus/rules/*.yaml")
	fs.BoolVar(&c.tests, "tests", false, "also read what the build does not ship: tests (Go: _test.go files; Dart: test/ and the dependencies declared for development only; Rust: tests, examples, benches and [dev-dependencies])")
	fs.BoolVar(&c.noDeps, "no-deps", false, "do not read the source of the dependencies (which is done by default, the standard library's packages excepted: of it only the generic instantiations (slices.Clone, say) and the methods that are needed (called, or of a runtime type) are analysed, see -dep-depth; so that calls into them are followed instead of guessed): lighter (about a sixth of the memory), and every call into a dependency is a guess. Dart: the packages that the code imports (package:) are not read. Rust: only the workspace members are read, and a call into a dependency is an unmodeled_library_call. Go: what is read is what the patterns name: a package that the patterns do not name is not read even when it is in the same module (only its types, from export data), and nor is a generic function of a dependency that the patterns do not name; a call into one has no body and is an unmodeled_library_call. To see the whole module, name ./... or leave -no-deps out")
	fs.BoolVar(&c.ownPackagesOnly, "own-packages-only", false, "read the source of the project's own packages only: what is under -C and the packages under -allow-deps-under (Go: the packages that the patterns name are read too, and ./... names every package of the main module under -C; the other packages under a -dep-dir are not read, even under -C, unless -allow-deps-under or -read-dep names them; Rust: by crate). The dependencies are not read (-read-dep adds named ones): a call into one is an unmodeled_library_call when no model has a row for it, and summary.dependencies_not_read lists them. A flow that went through the body of a dependency disappears unless a model covers it (a Dart protobuf message is followed by the bundled dart/protobuf pack)")
	fs.Var(&c.readDep, "read-dep", "PACKAGE: with -own-packages-only: read the source of this dependency too (repeatable). The import path of a Go package (PATH/... for it and what is under it), package:name of a Dart package, a Rust crate, as -body-replaced names them. What it imports is not read unless it is named too. A name that is no dependency (Go: that no package which is imported has; Dart: that the package_config.json of the project does not have; Rust: that cargo metadata does not have) is an error; -body-replaced wins over it")
	fs.Var(&c.allowDepsUnder, "allow-deps-under", "a directory outside the project whose packages may be read (repeatable). Dart: they are read as dependencies; the package_config.json of the project says where its dependencies are, and it is not trusted: only the project, the pub cache and the SDKs are read without being asked (a monorepo's sibling packages need this). Go and Rust: with -own-packages-only, the packages under it are read too. Rust: the sandbox does not read a path dependency outside the project, and this flag does not change that (the run is refused before the build): point -C at a directory that holds both, or, for code you trust, use -unsafe-host-exec. A directory that does not exist is an error")
	fs.Var(&c.depDirs, "dep-dir", "Go: a directory (relative to -C, or absolute) whose packages are read as dependencies (repeatable): their sources and sinks are not listed. Without it, the packages of the main module, of go.work and of a module that a replace points to by a directory are the project (a third-party copy that is put in place by a replace is the case for it). It is in summary.dep_dirs")
	fs.BoolVar(&c.deterministic, "deterministic-only", false, "ignore the rules decided by an LLM (origin: llm)")
	fs.Var(&c.bodyReplaced, "body-replaced", "PACKAGE: do not read the body of this package of the dependencies; the models stand for it (a call of its functions is the model's row, or unmodeled_library_call when there is none). The import path of a Go package, package:name of a Dart package, a Rust crate; the package named and no other, `PATH/...` for it and what is under it. For a try: the rule files declare it with body_replaced_packages, with the reason (repeatable)")
	fs.IntVar(&c.depLimit, "dep-depth", 0, "Go: do not read the body of a dependency that is N imports or more away from the project (the packages of the main module are at 0, what they import at 1); the models stand for them, as with -body-replaced, and a call into them is the model's row or unmodeled_library_call. A big dependency tree is read in seconds, with less memory, and the paths that go deeper than N are not followed. 0 (the default) reads every body. The standard library is not read as packages, so it is not counted here: only the generic functions it instantiates and the methods of its types (the wrappers included), whose bodies go/ssa builds from the source, are in the analysis; every other function of it is the model's row (the built-in std rows). What was left out is in summary.body_replaced_packages")
	fs.BoolVar(&c.dropAfterRead, "drop-after-read", false, "read the packages that are declared as the extractors do without the declaration, and leave their functions out of the program afterwards (the result is the same as when the extractor does not read them; it takes more time and memory; to compare the two) (development)")
	fs.BoolVar(&c.readDeclared, "read-declared-bodies", false, "read the body of the packages that the rule files and -body-replaced declare, and of the functions that rows of replaces_bodies stand for, as if there were no declaration: to compare the result with the one that leaves them out (summary.body_replaced_ignored says how many were left out)")
	usual(fs, "C", "rules", "rules-exclude", "no-builtin-rules", "no-builtin-sources-sinks", "no-project-rules", "tests", "no-deps", "own-packages-only", "read-dep", "allow-deps-under", "dep-dir", "deterministic-only", "body-replaced", "dep-depth", "read-declared-bodies")
	diagnostic(fs, "drop-after-read")
	stop := "stops a function that is on by default"
	for _, n := range []string{"no-builtin-rules", "no-builtin-sources-sinks", "no-project-rules", "no-deps", "deterministic-only"} {
		describe(fs, n, flagInfo{Not: stop})
	}
	for _, n := range []string{"own-packages-only", "read-dep"} {
		describe(fs, n, flagInfo{Not: "the range of the analysis: which dependencies are read"})
	}
	describe(fs, "tests", flagInfo{Not: "the range of the analysis"})
	describe(fs, "body-replaced", flagInfo{Not: "a way to try: the declaration is decided by package in the rule files"})
	describe(fs, "dep-depth", flagInfo{Not: "the range of the analysis: how deep into the dependencies the bodies are read"})
	describe(fs, "read-declared-bodies", flagInfo{Not: "a way to try: reads what the declaration leaves out, to compare"})
	kind(fs, "dir", "C", "allow-deps-under", "dep-dir")
	kind(fs, "file", "rules")
}

// ruleFiles are the -rules values that are files; packRefs are the ones that name a pack (`builtin:gin`).
func (c *common) ruleFiles() []string {
	var out []string
	for _, r := range c.rules {
		if !packs.IsRef(r) {
			out = append(out, r)
		}
	}
	return out
}

func (c *common) packRefs() []string {
	var out []string
	for _, r := range c.rules {
		if packs.IsRef(r) {
			out = append(out, r)
		}
	}
	return out
}

// selectPacks decides which packs this run loads, from the flags and the libraries the program that was read uses (nil: there is no
// program yet, and only the packs the flags name are loaded).
func (c *common) selectPacks(libs *packs.Deps, seen *packsSeen) (*packs.Selection, error) {
	all, err := loadShippedPacks()
	if err != nil {
		return nil, err
	}
	req := c.packRequest(all)
	req.Libraries, req.Decided = libs, c.decisions()
	if seen != nil {
		req.Manifest, req.Reading = seen.manifest, seen.reading
	}
	return packs.Select(all, req)
}

// packRequest is what the flags ask of the packs.
func (c *common) packRequest(all []*packs.Pack) packs.Request {
	include := c.packRefs()
	if c.allPacks && !c.noBuiltin {
		for _, p := range all {
			include = append(include, packs.Prefix+p.Pack.Ref())
		}
	}
	return packs.Request{Auto: !c.noBuiltin, Include: include, Exclude: c.rulesExclude}
}

// loadPacks sets packSummary and returns the packs' rule sets, which come after the engine's built-in ones, as the models that come
// from outside do.
func (c *common) loadPacks(libs *packs.Deps, seen *packsSeen) ([]*model.RuleSet, error) {
	c.packSummary = nil
	sel, err := c.selectPacks(libs, seen)
	if err != nil {
		return nil, err
	}
	c.packSummary = sel.Summary
	sets := sel.Sets
	if c.noBuiltinSS {
		for i, rs := range sets {
			sets[i] = rs.WithoutSourcesSinks()
		}
	}
	return sets, nil
}

// projectRuleFiles lists the rule files the analysed directory brings: <dir>/.rivus/rules/*.yaml, in name order.
func (c *common) projectRuleFiles() ([]string, error) {
	// Not filepath.Glob: the directory is a name, and may hold the characters of a pattern.
	rulesDir := filepath.Join(c.dir, ".rivus", "rules")
	if err := insideDir(c.dir, rulesDir); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(rulesDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
		return nil, fmt.Errorf("project rules: %w", err)
	}
	var found []string
	for _, e := range entries {
		if ext := filepath.Ext(e.Name()); !e.IsDir() && (ext == ".yaml" || ext == ".yml") {
			found = append(found, filepath.Join(rulesDir, e.Name()))
		}
	}
	sort.Strings(found)
	return found, nil
}

// loadRules loads the rules of a command that reads no program: the packs are the ones the flags name (-rules builtin:NAME, and
// every pack for allPacks). A command that reads code calls loadRulesBeforeRead, and the packs come after the code is read
// (finishRules).
func (c *common) loadRules(extra ...*model.RuleSet) (*model.Rules, error) {
	return c.buildRules(true, extra)
}

// loadRulesBeforeRead loads the rules without any pack: which of them a run needs is decided by what the program uses, and the
// program is not read yet.
func (c *common) loadRulesBeforeRead(extra ...*model.RuleSet) (*model.Rules, error) {
	c.packSummary = nil
	// a name of a pack that does not exist is refused now, not after the code is read
	if _, err := c.selectPacks(nil, nil); err != nil {
		return nil, err
	}
	return c.buildRules(false, extra)
}

func (c *common) buildRules(withPacks bool, extra []*model.RuleSet) (*model.Rules, error) {
	var sets []*model.RuleSet
	if !c.noBuiltin {
		b, err := builtin.Load()
		if err != nil {
			return nil, err
		}
		if c.noBuiltinSS {
			for i, rs := range b {
				b[i] = rs.WithoutSourcesSinks()
			}
			fmt.Fprintln(os.Stderr, "rivus: the sources and the sinks of the built-in rules are not loaded (-no-builtin-sources-sinks); the other sections are")
		}
		sets = append(sets, b...)
	}
	if withPacks {
		packSets, err := c.loadPacks(nil, nil)
		if err != nil {
			return nil, err
		}
		sets = append(sets, packSets...)
	}
	// The rules of the project: the sources, sinks and sanitizers of its own
	// code, and the models of the libraries it uses that the built-in ones do
	// not cover. They live with the code and are read without a flag.
	paths := c.ruleFiles()
	project := map[string]bool{}
	if !c.noProject {
		found, err := c.projectRuleFiles()
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			fmt.Fprintf(os.Stderr, "rivus: project rules: %s\n", p)
			project[p] = true
		}
		paths = append(found, paths...)
	}
	for _, path := range paths {
		// A rule file that the analysed directory brings is not read through a link: it would be the file
		// of another place (its content shows in the message of an error, and is read as rules).
		if project[path] {
			if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("%s: a project rule file is a symbolic link, and is not read (-no-project-rules leaves the project's rules out)", path)
			}
		}
		var f *os.File
		var err error
		if project[path] {
			// Only a regular file: a named pipe that the project brings would make the open wait for a writer for ever (no -timeout runs yet), and a
			// device or a socket is not a rule file. O_NONBLOCK makes the open of a pipe return, so that the kind of the file is looked at on the file
			// that was opened (nothing can be put in its place between the look and the read). It does nothing to a regular file.
			f, err = os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
			if err != nil {
				return nil, err
			}
			if fi, serr := f.Stat(); serr != nil || !fi.Mode().IsRegular() {
				f.Close()
				return nil, fmt.Errorf("%s: a project rule file is not a regular file (a pipe, a device or a socket), and is not read (-no-project-rules leaves the project's rules out)", path)
			}
		} else if f, err = os.Open(path); err != nil {
			return nil, err
		}
		rs, err := model.Parse(f, path)
		f.Close()
		if err != nil {
			if project[path] {
				// Not the message of the decoder: it quotes keys and values of the file.
				err = projectRuleError(path, err)
			}
			return nil, err
		}
		rs.Project = project[path]
		sets = append(sets, rs)
	}
	sets = append(sets, extra...)
	flagSet, err := c.bodyReplacedSet()
	if err != nil {
		return nil, err
	}
	if flagSet != nil {
		sets = append(sets, flagSet)
	}
	var rules *model.Rules
	if c.deterministic {
		rules = model.WithoutOrigin(model.OriginLLM, sets...)
	} else {
		rules = model.Merge(sets...)
	}
	if err := rules.Validate(); err != nil {
		return nil, err
	}
	if c.readDeclared {
		c.declIgnored = len(rules.Declared) + len(rules.DeclaredTypes)
		rules = rules.WithDeclarations(nil, nil)
		rules.ReadAllBodies()
	}
	for _, w := range rules.CallWarnings() {
		fmt.Fprintf(os.Stderr, "rivus: warning: %s\n", w)
	}
	return rules, nil
}

// load reads the code: the Go packages, and the neutral IR made of them.
// withGraph also builds what the call graph needs (the analysis does; the
// listing of sites does not).
func (c *common) load(patterns []string, withGraph bool, rules *model.Rules) (*loaded, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	opts := gossa.Options{Tests: c.tests, NaiveForm: true, WithLifted: withGraph, Deps: !c.noDeps && withGraph, DepDirs: c.depDirs, Session: c.session, HashParsed: c.hashParsed}
	if withGraph {
		opts.OnLifted = goir.LiftedTable
	}
	if c.memStop != nil {
		opts.Context = c.memStop.context()
	}
	if r := c.replacing; r != nil {
		opts.OnModules = func(packageModules, moduleVersions map[string]string) error {
			sets, err := r.decide(model.LangGo, packs.PresentGo(&packs.GoBuild{PackageModules: packageModules, ModuleVersions: moduleVersions}))
			if err != nil {
				return err
			}
			return c.addPackSets(rules, sets)
		}
	}
	if c.readUnmodeled {
		rules.ReadUnmodeled()
		opts.OnTypes = func(pkgs []*packages.Package) {
			roots := make([]*types.Package, 0, len(pkgs))
			for _, pkg := range pkgs {
				if pkg.Types != nil {
					roots = append(roots, pkg.Types)
				}
			}
			rules.DropMismatched(sigcheck.NewIndex(roots))
		}
	}
	// with a replacement pack to decide, the declarations are not all known yet: the two functions ask the rules as they are then
	if (rules.HasDeclared() || c.replacing != nil) && !c.dropAfterRead {
		// the extractor does not read what the models stand for: the IR is the one
		// that dropReplacedBodies would make
		opts.ReplacedPackage = rules.SkipsPackage
		opts.ReplacedFunc = func(id string) bool { return rules.SkipsPackage(taint.UnitOf(id)) }
	}
	if c.ownPackagesOnly && opts.Deps {
		dirs, err := c.allowedDirs()
		if err != nil {
			return nil, err
		}
		opts.OwnOnly = &gossa.OwnOnly{Dirs: dirs, Read: c.readDepsOf[langGo]}
	}
	p, err := gossa.Load(c.dir, patterns, opts)
	if err != nil {
		return nil, err
	}
	return &loaded{gossa: p}, nil
}

// loadGo reads the Go packages the way every command that lists sites or
// analyses does: the IR is made, and the go/ssa program is kept until the packs are decided and the rules that name an interface
// method (match: implementations) are expanded against it (finishRules).
// "sites" and "analyze -sites" list the same sites because both come here.
func (c *common) loadGo(patterns []string, rules *model.Rules) (*loaded, error) {
	// The Go loader and the call graph do not look at -stop-memory for minutes (memwait.go)
	var l *loaded
	err := aside(c, func() (err error) {
		c.memStop.stall(stageExtract)
		l, err = readGo(c, patterns, rules)
		return err
	})
	if err != nil {
		return nil, err
	}
	return l, nil
}

// readGo is what loadGo does; it only reads the options.
func readGo(c *common, patterns []string, rules *model.Rules) (*loaded, error) {
	t0 := time.Now()
	l, err := c.load(patterns, true, rules)
	if err != nil {
		return nil, err
	}
	loadTime := time.Since(t0)
	t0 = time.Now()
	if err := c.extractGo(l, patterns, rules); err != nil {
		return nil, err
	}
	l.goStats = goExtractStats(l.gossa, map[string]int64{"load": loadTime.Milliseconds(), "lower": time.Since(t0).Milliseconds()})
	// what the extractor was told not to read is counted for the report (dropReplacedBodies)
	if l.gossa != nil {
		l.ir.DepsNotRead = append(l.ir.DepsNotRead, l.gossa.DepsNotRead...)
		units := make([]string, 0, len(l.gossa.BodiesNotRead))
		for u := range l.gossa.BodiesNotRead {
			units = append(units, u)
		}
		sort.Strings(units)
		for _, u := range units {
			l.ir.BodiesNotRead = append(l.ir.BodiesNotRead, ir.BodyNotRead{Unit: u, Functions: l.gossa.BodiesNotRead[u]})
		}
	}
	return l, nil
}

// loaded is the code read from Go packages.
type loaded struct {
	gossa *gossa.Program
	// goStats is what reading the Go code took (nil: there is none)
	goStats *extractstats.Language
	// ir is the program; when src is set, it is the header of it (its Funcs are not there)
	ir    *ir.Program
	texts ir.Texts
	// src is where the functions are when they are not in ir.Funcs (nil: they are)
	src ir.Source
	// disk is src when it keeps the functions in a file (nil: it does not); the part of a program that has other
	// languages too is in src, which then has them all
	disk *irspill.DiskSource
	// moreDisks are the files of the other languages of a program that has more than one (-verbose says what they did)
	moreDisks []*irspill.DiskSource
}

// source is the Source of the functions of the program.
func (l *loaded) source() ir.Source {
	if l.src != nil {
		return l.src
	}
	return ir.MemSource(l.ir)
}

// readIR reads a stream of the IR written by an extractor. The texts come from
// the stream too.
func readIR(path string, stop *memoryStop) (*loaded, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	prog, err := ir.Read(bufio.NewReaderSize(stop.reader(f), 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%s: %w%s", path, err, rebuildHint("", err))
	}
	// an extractor may write the functions of the dependencies (marked dep):
	// the ones nothing of the project reaches change nothing
	prog.Files = prog.SourceFiles()
	prog.PruneDeps()
	return &loaded{ir: prog, texts: ir.NewStreamTexts(prog)}, nil
}

// canonicalizeRules renames what the rules name to the names that the program uses (the aliases the extractor wrote: a Rust crate
// names an item by the path it shows, `pub use` and all, and the extractor by where it is defined). Without aliases nothing changes.
func canonicalizeRules(rules *model.Rules, src ir.Source) {
	if src == nil {
		return
	}
	if p := src.Header(); p != nil && len(p.TypeAliases) > 0 {
		rules.Canonicalize(p.CanonType())
	}
}

// expandSubtypes makes the rules that speak of the subtypes of a class
// (extends:) from the class hierarchy the extractor wrote, if there is one.
func expandSubtypes(rules *model.Rules, src ir.Source) {
	if src == nil || len(src.Header().Types) == 0 {
		return
	}
	rules.ExpandSubtypes(subtypeResolver{src})
}

type subtypeResolver struct{ src ir.Source }

func (r subtypeResolver) SubtypeMethods(super, with string) []model.MarkedMethod {
	var out []model.MarkedMethod
	for _, m := range ir.SubtypeMethods(r.src, ir.TypeID(super), ir.TypeID(with)) {
		out = append(out, model.MarkedMethod{Symbol: m.Symbol, Params: m.Params})
	}
	return out
}

func (r subtypeResolver) CallsFunction(symbol string) bool { return ir.CallsFunction(r.src, symbol) }

// depsNotRead are the dependencies that the extractors left out (ir.Program.DepsNotRead), once each and in order.
func (l *loaded) depsNotRead() []string {
	out := slices.Clone(l.ir.DepsNotRead)
	slices.Sort(out)
	return slices.Compact(out)
}

// testsSkipped is what was left out because the build does not ship it: the _test.go files, and what an
// extractor said it did not read. Nil when nothing was.
func (l *loaded) testsSkipped() *ir.TestsSkipped {
	var t *ir.TestsSkipped
	if l.ir != nil {
		t = t.Add(l.ir.TestsSkipped)
	}
	if l.gossa != nil && l.gossa.TestFilesSkipped > 0 {
		t = t.Add(&ir.TestsSkipped{Files: l.gossa.TestFilesSkipped})
	}
	if l.gossa != nil && l.gossa.IgnoredFiles > 0 {
		t = t.Add(&ir.TestsSkipped{OutsideBuildFiles: l.gossa.IgnoredFiles, OutsideBuildFileNames: l.gossa.IgnoredFileNames})
	}
	if t.Empty() && (t == nil || (len(t.Notes) == 0 && t.SkippedDirs == 0 && t.OutsideBuildFiles == 0)) {
		return nil
	}
	return t
}

// loadErrors are what could not be read, from the packages or the stream.
func (l *loaded) loadErrors() []ir.LoadError {
	if l.gossa == nil {
		return l.ir.LoadErrors
	}
	// With several languages, the errors of the Go packages are also in the
	// program (goir.AddTexts copies them): each is counted once.
	out := append([]ir.LoadError(nil), l.gossa.LoadErrors...)
	copied := map[ir.LoadError]int{}
	for _, e := range l.gossa.LoadErrors {
		copied[e]++
	}
	for _, e := range l.ir.LoadErrors {
		if copied[e] > 0 {
			copied[e]--
			continue
		}
		out = append(out, e)
	}
	return out
}

// packages lists the units that were analysed: the import paths of the Go
// packages, and the units (packages, crates) of the functions of an IR that
// did not come from Go packages.
func (l *loaded) packages(src ir.Source) []string {
	seen := map[string]bool{}
	var out []string
	add := func(u string) {
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	if l.gossa != nil {
		for _, p := range l.gossa.PkgPaths {
			add(p)
		}
	}
	if l.ir != nil {
		for i, n := 0, src.Len(); i < n; i++ {
			h := src.Head(i)
			if h.Gone {
				continue
			}
			id := string(h.ID)
			// the Go functions of a program that has Go packages are listed by them
			if l.gossa != nil && !report.ForeignID(id) {
				continue
			}
			add(report.UnitOf(id))
		}
	}
	return out
}

// extract makes the IR. The analysis needs every function with a body, the
// dependencies included, and the call graph; the listing of sites needs the
// functions of the loaded packages only.
func (l *loaded) extract(withGraph, spill bool) error {
	opts := goir.Options{All: withGraph, NoCandidates: !withGraph}
	var b *irspill.Builder
	if spill {
		// each function goes to the file when it is converted: the program does not hold it
		b = newSpillBuilder()
		opts.Emit = b.Add
	}
	prog, err := goir.Extract(l.gossa, opts)
	if err != nil {
		return err
	}
	l.ir = prog
	if b != nil {
		b.SortByID() // the order of the program that Extract returns
		l.disk = b.Source(prog)
		l.src = l.disk
	}
	l.texts = goir.NewTexts(l.gossa)
	// The go/ssa programs are the largest thing in memory: the caller lets go of them (finishRules) once the rules are expanded.
	return nil
}

func writeJSON(w io.Writer, v any) error {
	if err := report.WriteJSON(w, v); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

// target is the revision of the code that was analysed. For an IR stream the
// code is not in the directory the command runs in, so a revision is recorded
// only when -C says where it is.
func (c *common) target(fromIR bool) *vcs.Target {
	if fromIR && !c.dirSet {
		return nil
	}
	return vcs.Detect(c.dir)
}

// insideDir fails when rulesDir, with every link in its path followed, is outside dir: the directory of the
// rules that the analysed code brings must not be another place.
func insideDir(dir, rulesDir string) error {
	real, err := filepath.EvalSymlinks(rulesDir)
	if err != nil {
		return nil // not there: nothing is read
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil
	}
	rel, err := filepath.Rel(root, real)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s: the project rules directory is outside the analysed directory (a symbolic link), and is not read (-no-project-rules leaves the project's rules out)", rulesDir)
	}
	return nil
}

var ruleErrLine = regexp.MustCompile(`line (\d+)`)

// projectRuleError is the error of a rule file that the analysed directory brings: the file and the line, and
// not what the parser says of the content.
func projectRuleError(path string, err error) error {
	if m := ruleErrLine.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Errorf("%s: the project rule file is not valid (line %s; run it with -rules to see why)", path, m[1])
	}
	return fmt.Errorf("%s: the project rule file is not valid (run it with -rules to see why)", path)
}
