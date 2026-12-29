package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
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

	"github.com/yagihash/rivus/internal/model/builtin"

	"github.com/yagihash/rivus/internal/extractstats"
	"github.com/yagihash/rivus/internal/frontend/accept"
	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irspill"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/vcs"
	"golang.org/x/tools/go/packages"
)

// multiFlag collects a repeatable string flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func newCommon() common { return common{commonRun: &commonRun{}} }

// common holds the flags shared by the commands that analyse code.
type common struct {
	// commonRun is what a run of the analysis writes; every other field is a setting, which no run changes.
	*commonRun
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
	// untrusted says that the code is not trusted: the go commands get goenv.Untrusted, and the project's rules are not
	// read.
	untrusted bool
	tests     bool
	// noDeps leaves out the source of the dependencies (the default reads it, the standard library excepted).
	noDeps bool
	// ownPackagesOnly leaves the dependencies out, and readDep names the ones that are read all the same (readdep.go).
	ownPackagesOnly bool
	readDep         multiFlag
	// allowDepsUnder: directories outside the project whose packages may be read (Dart: as dependencies; Go and Rust:
	// with -own-packages-only).
	allowDepsUnder multiFlag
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
	// allPacks loads every pack, whatever the dependencies say (`models versions` lists the records of all of them).
	allPacks bool
	// extractor, if set, makes the IR of the Go code in place of goir.Extract (a test sets it: extractor.go). No flag.
	extractor *accept.Extractor
	// irSpill keeps the functions of the IR in a file and reads them when a reader asks for them. It is on:
	// a test sets it off to compare with the IR in memory. No flag and no variable: the result is the same.
	irSpill bool
	// readUnmodeled reads the bodies of the Go and Dart functions that no row stands for, in the packages that a shipped
	// declaration names (model.Rules.ReadUnmodeled). No flag sets it.
	readUnmodeled bool
}

// commonRun is what reading the code and the rules writes. It is apart from the settings so that an analysis that is run again
// (reanalyze) starts from the settings as they were, and hands over only what it wrote.
type commonRun struct {
	// scope is the languages whose shipped files are read: those of the code and of what the user's files and flags are
	// about (coverScope). The zero value is all, which a command that reads no program takes.
	scope builtin.Scope
	// readDepsOf are the names of -read-dep by the language that is told them (checkOwnPackages).
	readDepsOf map[string][]string
	// extractorBodyReplaced are the packages the extractors of Dart and Rust are told not to read (loadLangs sets it).
	extractorBodyReplaced []string
	// extractorBodyRowed are the Dart packages whose extractor reads the bodies for the rows to decide (readUnmodeled).
	extractorBodyRowed []string
	// rowSignatures are the signatures of rows that the Dart extractor holds against the program, and rowMismatches the ones
	// it found to be for another type (rowsignatures.go).
	rowSignatures []model.RowSignature
	rowMismatches map[model.RowSignature]bool
	// goSignatures is what the types of the Go program say of the signed entries, mismatched those that are left out, and
	// relaid that the rules were made anew without them (checkGoSignatures).
	goSignatures map[modelfile.Signed]goSignature
	mismatched   map[modelfile.Signed]bool
	relaid       bool
	// packSummary is what loadRules decided about the packs (nil: nothing to say); summary.packs of the result.
	packSummary *packs.Summary
	// bundles are the rule sets of the reading under way (rulebundles.go).
	bundles *ruleBundles
	// userFiles are the rule files of -rules and of the project, as buildRules read them.
	userFiles []userFile
	// namedPacks are the packs that the flags name, which userFiles are layered with (buildRules sets it).
	namedPacks []string
	// stdTables counts the tables of the standard library that were made (goStdTable).
	stdTables int
	// declIgnored is how many declarations readDeclared left out (buildFrom sets it).
	declIgnored int
	// memStop is -stop-memory of the run that is going on (nil: none)
	memStop *memoryStop
	// replacing decides the replacement packs of the reading under way (packsreplace.go); nil: there is nothing to decide.
	replacing *replacing
}

func (c *common) register(fs *flag.FlagSet) {
	c.dir = "."
	c.irSpill = true
	fs.Func("C", "directory to analyse from (default \".\")", func(v string) error {
		c.dir, c.dirSet = v, true
		return nil
	})
	fs.Var(&c.rules, "rules", "additional rule file (repeatable)")
	fs.Var(&c.rulesExclude, "rules-exclude", "`builtin:NAME`: do not load this pack, which otherwise comes in when the program read uses its library (repeatable)")
	fs.BoolVar(&c.noBuiltin, "no-builtin-rules", false, "do not load the built-in rules or the automatic packs (a pack named with -rules builtin:NAME is still loaded)")
	fs.BoolVar(&c.noBuiltinSS, "no-builtin-sources-sinks", false, "do not load the built-in sources and sinks, only yours are checked; the rest of the built-in models is still read")
	fs.BoolVar(&c.noProject, "no-project-rules", false, "do not load the rules found in <dir>/.rivus/rules/*.yaml")
	fs.BoolVar(&c.untrusted, "untrusted", false, "for Go code that is not trusted: no cgo, other toolchain, go.work or your GOFLAGS, and no project rules")
	fs.BoolVar(&c.tests, "tests", false, "also read what the build does not ship: tests (Go: _test.go; Dart: test/ and dev dependencies; Rust: tests, examples, benches, dev-dependencies)")
	fs.BoolVar(&c.noDeps, "no-deps", false, "do not read the source of the dependencies (read by default): lighter, but every call into one is a guess")
	fs.BoolVar(&c.ownPackagesOnly, "own-packages-only", false, "read the source of the project's own packages only; calls into dependencies are guesses, and flows through their bodies can disappear")
	fs.Var(&c.readDep, "read-dep", "`PACKAGE` (with -own-packages-only): read this dependency too: a Go import path or PATH/..., package:name, or a Rust crate (repeatable)")
	fs.Var(&c.allowDepsUnder, "allow-deps-under", "`dir`: a directory outside the project whose packages may be read; Go and Rust: only with -own-packages-only (repeatable)")
	fs.Var(&c.depDirs, "dep-dir", "`dir` (Go; relative to -C, or absolute): its packages are dependencies, so their sources and sinks are not listed (repeatable)")
	fs.Var(&c.bodyReplaced, "body-replaced", "`PACKAGE`: do not read this dependency's bodies, the models stand for them: a Go import path or PATH/..., package:name, a crate (repeatable)")
	fs.IntVar(&c.depLimit, "dep-depth", 0, "Go: do not read bodies of dependencies `N` or more imports from the project; the models stand for them (0, the default: read all)")
	fs.BoolVar(&c.dropAfterRead, "drop-after-read", false, "read the declared-away packages anyway and drop their functions afterwards, to compare the results (development)")
	fs.BoolVar(&c.readDeclared, "read-declared-bodies", false, "read the bodies that model files and -body-replaced declare away, to compare with the result that leaves them out")
	usual(fs, "C", "rules", "rules-exclude", "no-builtin-rules", "no-builtin-sources-sinks", "no-project-rules", "untrusted", "tests", "no-deps", "own-packages-only", "read-dep", "allow-deps-under", "dep-dir", "body-replaced", "dep-depth", "read-declared-bodies")
	diagnostic(fs, "drop-after-read")
	stop := "stops a function that is on by default"
	for _, n := range []string{"no-builtin-rules", "no-builtin-sources-sinks", "no-project-rules", "no-deps"} {
		describe(fs, n, flagInfo{Not: stop})
	}
	for _, n := range []string{"own-packages-only", "read-dep"} {
		describe(fs, n, flagInfo{Not: "the range of the analysis: which dependencies are read"})
	}
	describe(fs, "tests", flagInfo{Not: "the range of the analysis"})
	describe(fs, "untrusted", flagInfo{Not: "how far the code is trusted: what reading it may run and load"})
	describe(fs, "body-replaced", flagInfo{Not: "a way to try: the declaration is decided by package in the model files"})
	describe(fs, "dep-depth", flagInfo{Not: "the range of the analysis: how deep into the dependencies the bodies are read"})
	describe(fs, "read-declared-bodies", flagInfo{Not: "a way to try: reads what the declaration leaves out, to compare"})
	kind(fs, "dir", "C", "allow-deps-under", "dep-dir")
	kind(fs, "file", "rules")
}

// readsProjectRules says whether the rules of the analysed directory are loaded.
func (c *common) readsProjectRules() bool { return !c.noProject && !c.untrusted }

// goEnv is the environment of the go commands of this run. For code that is trusted, it also makes the toolchain that the
// module asks for the `go` of rivus (goenv.Env.UseToolchainOf), so whatever runs `go` for c.dir asks here first.
func (c *common) goEnv() (goenv.Env, error) {
	if !c.untrusted {
		e := goenv.Env{}
		e.UseToolchainOf(context.Background(), c.dir)
		return e, nil
	}
	e, err := goenv.Untrusted(context.Background(), c.dir)
	if err != nil {
		return goenv.Env{}, fmt.Errorf("-untrusted: %w", err)
	}
	return e, nil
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
	all, err := loadShippedPacks(c.scope)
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
			include = append(include, packs.Prefix+p.Ref())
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
	rules, err := c.buildRules(true, extra)
	if err == nil {
		noteRemovals(terminalStderr(), rules)
		noteUnreceivedLabels(terminalStderr(), rules)
		noteIdleLines(terminalStderr(), rules)
	}
	return rules, err
}

// loadRulesBeforeRead loads the rules without any pack: which of them a run needs is decided by what the program uses, and the
// program is not read yet.
func (c *common) loadRulesBeforeRead(extra ...*model.RuleSet) (*model.Rules, error) {
	c.packSummary = nil
	// a name of a pack that does not exist is refused now, not after the code is read
	if err := c.coverScope(nil); err != nil {
		return nil, err
	}
	if _, err := c.selectPacks(nil, nil); err != nil {
		return nil, err
	}
	return c.buildRules(false, extra)
}

func (c *common) buildRules(withPacks bool, extra []*model.RuleSet) (*model.Rules, error) {
	if !c.noBuiltin && c.noBuiltinSS {
		sayf("rivus: the sources and the sinks of the built-in rules are not loaded (-no-builtin-sources-sinks); the other sections are\n")
	}
	// The rules of the project: the sources, sinks and sanitizers of its own
	// code, and the models of the libraries it uses that the built-in ones do
	// not cover. They live with the code and are read without a flag.
	paths := c.ruleFiles()
	project := map[string]bool{}
	if c.readsProjectRules() {
		found, err := c.projectRuleFiles()
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			sayf("rivus: project rules: %s\n", p)
			project[p] = true
		}
		paths = append(found, paths...)
	}
	var users []userFile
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
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			if project[path] {
				// Not the message of the reader: it can quote the content of the file.
				err = projectRuleError(path, err)
			}
			return nil, err
		}
		// said as it is for a file of the project too: it quotes nothing of the file
		if old := modelfile.OldFormat(path, data); old != nil {
			return nil, old
		}
		users = append(users, userFile{path: path, data: data, project: project[path]})
	}
	c.userFiles = users
	if err := c.coverScope(users); err != nil {
		return nil, err
	}
	excluded, err := excludedPacks(c.scope, c.rulesExclude)
	if err != nil {
		return nil, err
	}
	l := layerer{scope: c.scope, noBuiltin: c.noBuiltin, noBuiltinSS: c.noBuiltinSS, excluded: excluded}
	// the packs that the flags name, which the user's files are layered with from the start
	var named []string
	if len(users) > 0 {
		sel, err := c.selectPacks(nil, nil)
		if err != nil {
			return nil, err
		}
		for _, rs := range sel.Sets {
			named = append(named, rs.Pack.Ref())
		}
	}
	c.namedPacks = named
	layered, err := l.layerUser(users, named)
	if err != nil {
		return nil, err
	}
	var packSets []*model.RuleSet
	if withPacks {
		if packSets, err = c.loadPacks(nil, nil); err != nil {
			return nil, err
		}
		if layered != nil {
			// these are the packs that the flags name, each of which was layered
			packSets = layered.packSets(named)
		}
	}
	tail := slices.Clone(extra) // made by their callers, From included
	flagSet, err := c.bodyReplacedSet()
	if err != nil {
		return nil, err
	}
	if flagSet != nil {
		tail = append(tail, flagSet)
	}
	bundles, err := l.bundle(layered, packSets, users, tail)
	if err != nil {
		return nil, err
	}
	if layered != nil {
		bundles.keepForLater(l, users, len(tail))
	}
	c.bundles = bundles
	rules := &model.Rules{}
	if err := c.rebuildRules(rules); err != nil {
		return nil, err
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
	opts.OnTypes = func(pkgs []*packages.Package) error { return c.checkGoSignatures(rules, pkgs) }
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
	env, err := c.goEnv()
	if err != nil {
		return nil, err
	}
	opts.GoEnv = env
	p, err := gossa.Load(c.dir, patterns, opts)
	if err != nil {
		return nil, err
	}
	return &loaded{gossa: p}, nil
}

// goStdTable is what the Go extractor takes the standard library to call, where the user's files change it (nil: there is
// no such file, and the table is the shipped one).
func (c *common) goStdTable() (*goir.StdTable, error) {
	if len(c.userFiles) == 0 {
		return nil, nil
	}
	c.stdTables++
	return stdTable(c.scope, c.userFiles, c.namedPacks, c.mismatched)
}

// loadGo reads the Go packages the way every command that lists sites or
// analyses does: the IR is made, and the go/ssa program is kept until the packs are decided and the rules that name an interface
// method (match: implementations) are expanded against it (finishRules).
// "sites" and "analyze -sites" list the same sites because both come here.
func (c *common) loadGo(patterns []string, rules *model.Rules) (*loaded, error) {
	// made here, where it is decided that Go code is read: the other languages have no use for it. Before the load, so that
	// the layering is not held beside the go/ssa program
	std, err := c.goStdTable()
	if err != nil {
		return nil, err
	}
	// The Go loader and the call graph do not look at -stop-memory for minutes (memwait.go)
	var l *loaded
	err = aside(c, func() (err error) {
		c.memStop.stall(stageExtract)
		l, err = readGo(c, patterns, rules, std)
		return err
	})
	if err != nil {
		noteOldGo(c, []ir.LoadError{{Message: err.Error()}})
		return nil, err
	}
	return l, nil
}

// readGo is what loadGo does; it only reads the options.
func readGo(c *common, patterns []string, rules *model.Rules, std *goir.StdTable) (*loaded, error) {
	t0 := time.Now()
	l, err := c.load(patterns, true, rules)
	if err != nil {
		return nil, err
	}
	loadTime := time.Since(t0)
	// the table was made before the types said which entries are left out
	if c.mismatched != nil {
		if std, err = c.goStdTable(); err != nil {
			return nil, err
		}
	}
	// before the extraction, which lets go of the loaded packages
	c.findModulesNotIncluded(l.gossa, patterns)
	t0 = time.Now()
	if err := c.extractGo(l, patterns, rules, std); err != nil {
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
	// typeFacts is what the types of the Go program say of the functions that the user's rows name an argument of
	// (typeFactsOf; empty: not asked, or the program was not read from Go)
	typeFacts typeFacts
	// withoutNone are the rules that say what the user's `value_from: none`s take away (sourcesWithoutNone; nil: there is none)
	withoutNone *model.Rules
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

// expandSubtypes makes the rules that speak of the subtypes of a class
// (extends:) from the class hierarchy the extractor wrote, if there is one. It returns what became of each (nil: there
// is no hierarchy, so none of them has a method).
func expandSubtypes(rules *model.Rules, src ir.Source) []model.Expansion {
	if src == nil || len(src.Header().Types) == 0 {
		return nil
	}
	return rules.ExpandSubtypes(subtypeResolver{src})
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
func (l *loaded) extract(withGraph, spill bool, std *goir.StdTable) error {
	opts := goir.Options{All: withGraph, NoCandidates: !withGraph, Std: std}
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
