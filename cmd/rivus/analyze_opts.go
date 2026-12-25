package main

import (
	"flag"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// analyzeOpts are the flags common to the commands that run the analysis.
type analyzeOpts struct {
	common
	// onRules, when set, is called with the rules once loaded, before the code is read (query -sink uses it to keep
	// its own sink off a call that a rule already names).
	onRules func(*model.Rules)
	// dropFuncs are the functions of dependencies (by ID) that the analysis leaves out, as -body-replaced does for a package:
	// the ones that a limit stopped in an earlier round (reanalyze). cuts are the functions that the last analysis had stopped.
	dropFuncs map[string]bool
	cuts      []report.CutFunction
	limits    internalLimits // from the environment, read once by analyze
	// deadline is when -timeout ends for the analysis that runs or ran (zero: no limit, or it has not begun), and
	// unstored how many findings the limit left out of the graph file.
	deadline time.Time
	unstored int
	// memWriteGrace replaces runlimit.MemoryGrace (tests); 0 keeps it.
	memWriteGrace time.Duration
	// earlier are the functions that the earlier analyses left out, so that what is written to the flow layer already says them.
	earlier    [][]report.CutFunction
	k          int
	depK       int
	depKSet    bool // -dep-k was given
	kSet       bool // -k was given
	sccCoarsen int  // -scc-coarsen
	verbose    bool
	// memPhases is the peak memory of each phase of the run so far (summary.memory_phases)
	memPhases []report.MemoryPhase
	// namesFrom is where the arguments written after "--" begin among the patterns, counted from 1 (0: there is no "--"); see takeArgs
	namesFrom int
	cpuProf   string
	lockProf  string
	memProf   string
	// the diagnostics
	passStats bool
	// heavy, set by "models heavy", takes the costs of the functions of every analysis of the run (taint.Options.FuncCosts)
	heavy *heavyRun
	// flowStops is taint.Options.FlowStops: set by the command that reports it ("models coverage"), no flag of its own
	flowStops     bool
	passStatsTop  int
	passStatsSort string
	traceElement  string
	// lockLangs are the languages whose extractor ran in this run (Dart, Rust): their lock file, in -C, says the versions
	// (unverifiedFromLocks). Set by loadLangs, so a run from -ir has none.
	lockLangs []string
	// rustIsolation is how the Rust project was read (set when it was); it goes to the summary
	rustIsolation *report.Isolation
	// extractMetrics is what the extractors cost (stats.ir_bytes, extractor_ms, read_ms)
	extractMetrics extractMetrics
	// extractorChecks are the answers of the extractors that ran, before they read (summary.extractor); cmdMemo are the commands of the extractors
	// that were found (asked once: the Dart one says on the standard error why a compiled executable is not used)
	extractorChecks []report.ExtractorCheck
	cmdMemo         map[string][]string
	timeout         time.Duration
	// funcTimeout bounds the analysis of one function.
	funcTimeout time.Duration
	passes      int
	// maxMemory is -max-memory as given ("" when it was not); memLimit is what was decided from it (analyze sets it)
	maxMemory string
	// stopMemory is -stop-memory as given ("" when it was not)
	stopMemory string
	memLimit   memoryLimit
	numeric    bool
	charTaint  bool
	// charTaintSet: -char-taint was given (true or false), so that the line about it with -numeric-taint is for a person who asked for both
	charTaintSet bool
	workers      int
	// lang is the language to read: auto (what the directory holds), or a list.
	lang string
	yes  bool
	// what the question of -lang auto (a Rust project in the directory) uses; a test replaces them. isTerminal: is the
	// standard input a terminal (nil: ask the system; never true in a test binary). confirmIn: where the answer is read
	// from (nil: the standard input). sandboxCheck, installCheck: nil is the system's.
	isTerminal   func() bool
	confirmIn    io.Reader
	sandboxCheck func() error
	installCheck func() error
	// the languages are decided once for a run: the answer to the question is not asked twice
	langsDone bool
	langsKey  string
	langsOut  []string
	langsErr  error
	// skipped are the languages of the directory that were not read, and why (summary.unread.skipped_languages)
	skipped                      []report.SkippedLanguage
	dartExtractor, rustExtractor string
	// the isolation of the Rust extractor
	unsafeHostExec   bool
	isolationTimeout time.Duration
	noFetch          bool
	isolationEnv     multiFlag
	isolationRead    multiFlag
	isolationMaxOut  int64
	allowFetchHosts  multiFlag
	maxImpl          int
	// irFile is a stream of the neutral IR made by an extractor of another
	// language (rivus debug extract writes the same form): the analysis starts there.
	irFile string
	// irOut is the file `index -ir-out` writes the extractor's stream to (see irout.go); irOutUsed is the language whose stream went there
	irOut, irOutUsed string
	// afterRead, if set, is called with the program once the graph is built
	// and before the analysis (what the structure layer of the graph file is made from).
	// structureOnly stops after afterRead: analyze returns no report.
	structureOnly bool
	// categories is what `analyze` reports, by category (nil: everything, as before). It cuts the list of findings once the analysis
	// is done; the graph, the index and the analysis itself do not see it.
	categories *categoryFlags
	// graphPath is the graph file that afterRead writes (set by graphIndexer): the findings are added to it once the report is built.
	graphPath string
	afterRead func(l *loaded, rules *model.Rules, st *sites.Result, g *sg.Program, bodies map[string]string) error
}

// registerLanguages adds the flags that say which languages are read and how (the Rust extractor runs under a sandbox). The commands that
// read the code of a directory (analyze, index, sites, ...) have them.
func (o *analyzeOpts) registerLanguages(fs *flag.FlagSet) {
	fs.StringVar(&o.lang, "lang", langAuto, "languages to read: "+langAuto+" (what the directory holds: go.mod / go.work, pubspec.yaml, Cargo.toml; a Rust project is read after a question [Y/n] on the terminal, or with -yes, because reading it builds it; where there is no sandbox it is not read), or "+strings.Join(languageNames, ", ")+", separated by commas (-lang rust asks nothing). The answer makes a different index")
	fs.BoolVar(&o.yes, "yes", false, "-lang auto: read the Rust project of the directory without asking (what the question would say yes to; needed where there is no terminal to ask)")
	fs.StringVar(&o.dartExtractor, "dart-extractor", "", "command of the Dart extractor (default: $RIVUS_DART_EXTRACTOR, then rivus-dart)")
	fs.StringVar(&o.rustExtractor, "rust-extractor", "", "command of the Rust extractor (default: $RIVUS_RUST_EXTRACTOR, then rivus-rust)")
	fs.BoolVar(&o.unsafeHostExec, "unsafe-host-exec", false, "run the Rust extractor on this machine, with your rights: the build scripts and proc macros of the project run here. Only for code you trust (default: under the sandbox of the system (Seatbelt on macOS, Landlock and seccomp on Linux); on another system nothing is run without this flag; also RIVUS_UNSAFE_HOST_EXEC=1)")
	fs.DurationVar(&o.isolationTimeout, "isolation-timeout", 30*time.Minute, "stop a stage of the Rust extraction (fetch, extract) after this long")
	fs.BoolVar(&o.noFetch, "no-fetch", false, "do not fetch the dependencies of the Rust project (use what an earlier run fetched)")
	fs.Var(&o.isolationEnv, "isolation-env", "NAME=VALUE for the build of the Rust project (repeatable). The value is written here (given to the stage that extracts, not to the one that fetches); nothing is taken from your environment (a build script that needs a setting that it would fetch otherwise, like LOCAL_ASSETS_PATH)")
	fs.Var(&o.isolationRead, "isolation-read", "PATH: a directory or file of this machine that the build of the Rust project may read besides the project and its dependencies (repeatable; not your home directory)")
	fs.Int64Var(&o.isolationMaxOut, "isolation-max-output", 4<<30, "the most bytes the Rust extractor may write (the stream of the IR)")
	fs.Var(&o.allowFetchHosts, "allow-fetch-host", "HOST: let the fetch stage of the Rust project (under the sandbox, with a network) get from this host, which Cargo.lock names (git dependencies on any host, other registries; by default only crates.io is allowed). The repository can send the fetch on to other places (its submodules, redirects); that is not prevented until the network of the fetch stage is narrowed (repeatable)")
	usual(fs, "lang", "yes", "dart-extractor", "rust-extractor", "unsafe-host-exec", "isolation-env", "isolation-read")
	diagnostic(fs, "isolation-timeout", "no-fetch", "isolation-max-output", "allow-fetch-host")
	describe(fs, "yes", flagInfo{Not: "an answer to a question"})
	describe(fs, "unsafe-host-exec", flagInfo{Not: "takes the isolation off; never a default"})
	kind(fs, "enum:lang", "lang")
	kind(fs, "file", "dart-extractor", "rust-extractor", "isolation-read")
}

// charTaintOn says whether the marks of -char-taint are followed. Given (-char-taint, -char-taint=false) it is what was given; not
// given it is on only when Go is the only language read (Dart and Rust are not changed; an IR stream of -ir is not Go's), and it
// does nothing with -numeric-taint. langs are the languages read (nil: not known yet, -lang as it is written).
func (o *analyzeOpts) charTaintOn(langs []string) bool {
	if o.numeric || !o.charTaint {
		return false
	}
	if o.charTaintSet {
		return true
	}
	if o.irFile != "" {
		return false
	}
	if langs == nil {
		langs = strings.Split(o.lang, ",")
	}
	return len(langs) == 1 && langs[0] == langGo
}

// knownLangs are the languages read, when they are decided already (else nil).
func (o *analyzeOpts) knownLangs() []string {
	if o.langsDone && o.langsErr == nil {
		return o.langsOut
	}
	return nil
}

// charTaintValue is the flag -char-taint (on by default): it remembers that it was given.
type charTaintValue analyzeOpts

func (v *charTaintValue) String() string {
	if v == nil {
		return ""
	}
	return strconv.FormatBool(v.charTaint)
}

func (v *charTaintValue) Set(s string) error {
	b, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	v.charTaint, v.charTaintSet = b, true
	return nil
}

func (v *charTaintValue) IsBoolFlag() bool { return true }

// kValue is the flag -k: it remembers that it was given, so that the Dart default depth is not added to it.
type kValue analyzeOpts

func (v *kValue) String() string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(v.k)
}

func (v *kValue) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	v.k, v.kSet = n, true
	return nil
}

// depKValue is the flag -dep-k: it remembers that it was given, so that the default does not go deeper than -k.
type depKValue analyzeOpts

func (v *depKValue) String() string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(v.depK)
}

func (v *depKValue) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	v.depK, v.depKSet = n, true
	return nil
}

// depDepth is the access path depth that the functions of the dependencies get: -dep-k when it was given (0: the same as
// -k); else the default (2), but never deeper than -k (-k 1 gives 1 in the dependencies too).
func (o *analyzeOpts) depDepth() int {
	if o.depK <= 0 || (!o.depKSet && o.k < o.depK) {
		return o.k
	}
	return o.depK
}

func (o *analyzeOpts) register(fs *flag.FlagSet) {
	o.common.register(fs)
	o.registerLanguages(fs)
	// The usage text states the defaults itself. flag adds "(default N)" unless the value at registration prints as the zero
	// value, so the defaults are set after fs.Var (DefValue "0"); nothing reads DefValue for these two (the graph key
	// and record use o.k and o.depK).
	fs.Var((*kValue)(o), "k", "`int` maximum access path depth (default 3; a Dart function of the project cuts the paths without closure-captured steps at 4 and does not count the pointer steps, unless -k is given)")
	fs.Var((*depKValue)(o), "dep-k", "`n` maximum access path depth in the functions of the dependencies (default 2, but not deeper than -k when -dep-k is not given; 0: the same as -k; -dep-k 3 is the depth before the default was 2). A smaller depth makes the analysis of heavy dependencies cheaper and adds flows (a path that is cut stands for everything below it: access_path_truncated)")
	o.k, o.depK = taint.DefaultOptions().K, taint.DefaultOptions().DepK
	fs.IntVar(&o.sccCoarsen, "scc-coarsen", taint.DefaultSCCCoarsen, "`n` functions of the dependencies in one group of functions that call each other (a strongly connected component of the call graph) from which they are solved with access paths cut at depth 0, from the start (default 5500; 0: never). It keeps a very large group of dependencies from not finishing, and adds flows in it (scc_coarsened, depth_limit). It decides by the call graph only: the same on any machine")
	fs.IntVar(&o.workers, "workers", 0, "functions analysed at the same time (0: one per CPU; 1: one at a time). The result does not depend on it")
	fs.BoolVar(&o.numeric, "numeric-taint", false, "follow taint through numbers and bools (by default it stops there: they cannot carry an injection)")
	o.charTaint = true
	fs.Var((*charTaintValue)(o), "char-taint", "follow taint through one character read out of a text (a byte, a rune, a code unit), the arithmetic of it with a constant, and back into a text; a length, an index, a comparison and a number made of the character still stop. Findings that go through it carry the char_transform note. Does nothing with -numeric-taint. On by default for Go (-char-taint=false turns it off: then a character read out of a text stops the flow, as numeric_stop)")
	fs.BoolVar(&o.verbose, "v", false, "print the time of each phase to stderr")
	fs.IntVar(&o.maxImpl, "max-implementations", model.DefaultMaxImplementations, "default limit of match: implementations")
	fs.Func("max-memory", "`size` of the soft memory limit of the Go runtime: when the memory of the process nears it, the collector works harder (6GiB, 6GB, 512MiB, bytes; off: no limit, the default one too). Default: GOMEMLIMIT when it is set, else a quarter of the memory of the machine (of the cgroup if smaller), at least min(4GiB, half of it). Soft: below what the analysis holds live it is not kept and the collector runs all the time. The result does not depend on it (summary.memory_limit_*)", func(v string) error {
		if _, _, err := parseMemorySize(v); err != nil {
			return err
		}
		o.maxMemory = v
		return nil
	})
	fs.Func("stop-memory", "`size` of the memory at which the analysis stops, as it does at -timeout: when the memory in use of the process comes within 95% of it, the reason is \"memory\" in summary.incomplete_reasons (stats.memory_stopped, and the stage in stats.memory_stopped_stage: extract, load, taint or write) and on stderr, and the exit code is 4. In the analysis the findings so far and the functions not analysed are written, and it is looked at before each finding is built too (the flows left out are told in a depth_limit note; after an analysis that the limit stopped, the findings are built for at most 30 s more); before it (the code is read, the graph is made) there are no findings. It is looked at before each finding is written too, into the -db file and into the JSON: the findings left are not written, told in a depth_limit note (stage write; a writing that begins after the limit was reached goes on for at most 10 s; counted from the line, the findings are built for 30 s at most, written into the -db file until 40 s and into the JSON until 50 s) (6GiB, 6GB, 512MiB, bytes; off: no limit, the default). Unlike -max-memory it stops the run. Checked every 250 ms and at the end of each phase, and in the analysis before each function and inside it (a function stopped there is in summary.functions_cut as memory_stop): the run may go on a little after the limit (before the analysis, a step that is still going on is given 2 s and then left; in -batch it is finished), so give a size below the memory of the machine. When -max-memory and GOMEMLIMIT are not given, the soft limit is set to 80% of it. A run that has not ended 1 minute after the line was reached is ended with no result: exit code 4, the stage it was at on stderr", func(v string) error {
		if _, err := parseStopMemory(v); err != nil {
			return err
		}
		o.stopMemory = v
		return nil
	})
	fs.IntVar(&o.passes, "max-passes", taint.DefaultOptions().MaxPasses, "maximum number of passes over the program while summaries change (when it is reached, the result is written and the exit code is 4: summary.incomplete)")
	fs.DurationVar(&o.timeout, "timeout", 0, "stop the analysis after this long and report what was found, then exit with code 4 (analysis incomplete; summary.incomplete). The building of the findings counts too: the flows that are left out are told in a depth_limit note (after an analysis that the limit stopped, the findings are built for at most 30 s more). So does the writing of the findings into the -db file and into the JSON, counted from the start of the analysis: the findings left are not written, told in a depth_limit note (a writing that begins after the limit goes on for at most 30 s) (0: no limit). A run that does not end all the same (more than 1 minute after the limit in the analysis, or -timeout and 10 minutes in the reading of the code or in a step of the writing of the report that does not look at the limit) is ended with no result: exit code 4, the stage it was at on stderr")
	fs.DurationVar(&o.funcTimeout, "func-timeout", taint.DefaultOptions().FuncTimeout, "stop the analysis of one function after this long (it is then recorded as depth_limit, func_timeout: a clock, so the result then depends on the load of the machine)")
	fs.StringVar(&o.irFile, "ir", "", "analyse the neutral IR in this JSON Lines file (from an extractor of another language) instead of Go packages")
	fs.BoolVar(&o.passStats, "pass-stats", false, "add to stats what changed in the summaries in each pass (pass_changes), how big they were by the kind of output and how much was carried into callers (pass_sizes) and the functions without a model that tainted values reached the most (unmodeled_top); the findings are the same (development)")
	fs.IntVar(&o.passStatsTop, "pass-stats-top", taint.DefaultOptions().PassStatsTop, "with -pass-stats: how many packages packages_top lists (0: all of them) (development)")
	fs.StringVar(&o.passStatsSort, "pass-stats-sort", "reanalyses", "with -pass-stats: what packages_top is ordered by: "+orList(passStatsSorts, false)+" (equal values go by name; time is a clock, so it differs from run to run) (development)")
	fs.StringVar(&o.traceElement, "trace-element", "", "print to stderr where the taint of this source (a site ID) first leaves its function and enters a package variable; the findings are the same (development)")
	fs.StringVar(&o.memProf, "memprofile", "", "write a heap profile (allocations) to this file after the taint phase (development)")
	fs.StringVar(&o.lockProf, "lockprofile", "", "write the mutex and block profiles of the taint phase to <this>.mutex and <this>.block (development)")
	fs.StringVar(&o.cpuProf, "cpuprofile", "", "write a CPU profile of the taint phase to this file (development)")
	usual(fs, "workers", "numeric-taint", "char-taint", "v", "timeout", "max-memory", "stop-memory")
	describe(fs, "dep-k", flagInfo{Not: "tuning; the default is 2"})
	describe(fs, "scc-coarsen", flagInfo{Not: "tuning; the default is 5500 dependency functions in one component"})
	describe(fs, "v", flagInfo{Not: "output"})
	describe(fs, "numeric-taint", flagInfo{ChangesResult: true, Added: "2026-11-18", AddedBy: "a7cd15f8 (numbers and bools stop by default; this follows them)",
		KeepOff: "off is the design: a number or a bool cannot carry an injection, and following them costs time and findings; the flag is for a check, not a step to a default"})
	describe(fs, "char-taint", flagInfo{Not: "on by default for Go: a text taken apart a character at a time and put together again is followed; -char-taint=false turns it off"})
	diagnostic(fs, "k", "dep-k", "scc-coarsen", "max-implementations", "max-passes", "func-timeout", "ir", "pass-stats", "pass-stats-top", "pass-stats-sort", "trace-element", "memprofile", "lockprofile", "cpuprofile")
	kind(fs, "enum:pass-stats-sort", "pass-stats-sort")
	kind(fs, "file", "ir", "memprofile", "lockprofile", "cpuprofile")
}
