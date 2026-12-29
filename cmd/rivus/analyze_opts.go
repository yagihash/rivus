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

// newAnalyzeOpts and newCommon are the only places that make the run state: options made any other way have none, and the
// first run that writes to it fails.
func newAnalyzeOpts() analyzeOpts { return analyzeOpts{common: newCommon(), runState: &runState{}} }

// round is a copy of the options for one analysis: it shares the settings' values and writes to a run state of its own,
// which starts as that of o.
func (o *analyzeOpts) round() analyzeOpts {
	r := *o
	run, read := *o.runState, *o.commonRun
	r.runState, r.commonRun = &run, &read
	return r
}

// analyzeOpts are the flags common to the commands that run the analysis.
type analyzeOpts struct {
	// runState is what a run of the analysis writes; every other field is a setting, which no run changes.
	*runState
	common
	// onRules, when set, is called with the rules once loaded, before the code is read (query -sink uses it to keep
	// its own sink off a call that a rule already names).
	onRules func(*model.Rules)
	// dropFuncs are the functions of dependencies (by ID) that the analysis leaves out, as -body-replaced does for a package:
	// the ones that a limit stopped in an earlier round (reanalyze).
	dropFuncs map[string]bool
	limits    internalLimits // from the environment, read once by analyze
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
	// namesFrom is where the arguments written after "--" begin among the patterns, counted from 1 (0: there is no "--"); see takeArgs
	namesFrom int
	cpuProf   string
	lockProf  string
	memProf   string
	// the diagnostics
	passStats bool
	// funcCosts is taint.Options.FuncCosts, set by "models heavy": analyze returns the costs in Report.Costed. No result
	// of an analysis is kept in analyzeOpts: its value would flow to every function that takes the options, which makes
	// rivus's analysis of itself much more work.
	funcCosts bool
	// flowStops is taint.Options.FlowStops: set by the command that reports it ("models coverage"), no flag of its own
	flowStops     bool
	passStatsTop  int
	passStatsSort string
	traceElement  string
	timeout       time.Duration
	// funcTimeout bounds the analysis of one function.
	funcTimeout time.Duration
	passes      int
	// maxMemory is -max-memory as given ("" when it was not); runState.memLimit is what was decided from it
	maxMemory string
	// stopMemory is -stop-memory as given ("" when it was not)
	stopMemory string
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
	isTerminal                   func() bool
	confirmIn                    io.Reader
	sandboxCheck                 func() error
	installCheck                 func() error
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
	// irOut is the file `index -ir-out` writes the extractor's stream to (see irout.go)
	irOut string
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

// runState is what a run of the analysis writes (commonRun has the part of the reading).
type runState struct {
	// listsUnmatched says that the command lists unmatched_rules, and so says the `extend`s of packs that are not loaded itself, after that list.
	listsUnmatched bool
	// cuts are the functions that the analysis had stopped.
	cuts []report.CutFunction
	// deadline is when -timeout ends for the analysis that runs or ran (zero: no limit, or it has not begun), and
	// unstored how many findings the limit left out of the graph file.
	deadline time.Time
	unstored int
	// memPhases is the peak memory of each phase of the run so far (summary.memory_phases)
	memPhases []report.MemoryPhase
	// lockLangs are the languages whose extractor ran in this run (Dart, Rust): their lock file, in -C, says the versions
	// (unverifiedFromLocks). Set by loadLangs, so a run from -ir has none.
	lockLangs []string
	// readLangs are the languages that the run was to read (nil: an IR file), and signatures the signed entries that were
	// not found to fit (signatureChecks).
	readLangs  []string
	signatures []report.SignatureCheck
	// rustIsolation is how the Rust project was read (set when it was); it goes to the summary
	rustIsolation *report.Isolation
	// extractMetrics is what the extractors cost (stats.ir_bytes, extractor_ms, read_ms)
	extractMetrics extractMetrics
	// extractorChecks are the answers of the extractors that ran, before they read (summary.extractor); cmdMemo are the commands of the extractors
	// that were found (asked once: the Dart one says on the standard error why a compiled executable is not used)
	extractorChecks []report.ExtractorCheck
	cmdMemo         map[string][]string
	// memLimit is what was decided from -max-memory (analyze sets it)
	memLimit memoryLimit
	// the languages are decided once for a run: the answer to the question is not asked twice
	langsDone bool
	langsKey  string
	langsOut  []string
	langsErr  error
	// skipped are the languages of the directory that were not read, and why (summary.unread.skipped_languages)
	skipped []report.SkippedLanguage
	// irOutUsed is the language whose stream went into the file of -ir-out (analyzeOpts.irOut)
	irOutUsed string
}

// registerLanguages adds the flags that say which languages are read and how (the Rust extractor runs under a sandbox). The commands that
// read the code of a directory (analyze, index, sites, ...) have them.
func (o *analyzeOpts) registerLanguages(fs *flag.FlagSet) {
	fs.StringVar(&o.lang, "lang", langAuto, "languages to read: "+langAuto+" (what the directory holds; Rust only after a question or -yes), or "+strings.Join(languageNames, ", ")+", separated by commas")
	fs.BoolVar(&o.yes, "yes", false, "-lang auto: read the Rust project of the directory without asking (needed where there is no terminal to ask)")
	fs.StringVar(&o.dartExtractor, "dart-extractor", "", "command of the Dart extractor (default: $RIVUS_DART_EXTRACTOR, then rivus-dart)")
	fs.StringVar(&o.rustExtractor, "rust-extractor", "", "command of the Rust extractor (default: $RIVUS_RUST_EXTRACTOR, then rivus-rust)")
	fs.BoolVar(&o.unsafeHostExec, "unsafe-host-exec", false, "run the Rust extractor outside the sandbox: the project's build code runs with your rights; only for code you trust (or RIVUS_UNSAFE_HOST_EXEC=1)")
	fs.DurationVar(&o.isolationTimeout, "isolation-timeout", 30*time.Minute, "stop a stage of the Rust extraction (fetch, extract) after this long")
	fs.BoolVar(&o.noFetch, "no-fetch", false, "do not fetch the dependencies of the Rust project (use what an earlier run fetched)")
	fs.Var(&o.isolationEnv, "isolation-env", "`NAME=VALUE` for the build of the Rust project; nothing is taken from your environment (repeatable)")
	fs.Var(&o.isolationRead, "isolation-read", "`PATH` of a directory or file that the Rust build may also read; not your home directory (repeatable)")
	fs.Int64Var(&o.isolationMaxOut, "isolation-max-output", 4<<30, "the most bytes the Rust extractor may write (the stream of the IR)")
	fs.Var(&o.allowFetchHosts, "allow-fetch-host", "`HOST`: let the Rust fetch stage get from this host too (default: crates.io only); redirects and submodules are not restricted (repeatable)")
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
	fs.Var((*kValue)(o), "k", "`int` maximum access path depth (default 3; Dart project functions go to 4 on paths without closure captures, unless -k is given)")
	fs.Var((*depKValue)(o), "dep-k", "`n` maximum access path depth in dependency functions (default 2, not deeper than -k; 0: same as -k); smaller is cheaper and adds flows")
	o.k, o.depK = taint.DefaultOptions().K, taint.DefaultOptions().DepK
	fs.IntVar(&o.sccCoarsen, "scc-coarsen", taint.DefaultSCCCoarsen, "`n`: a call cycle of this many dependency functions or more is solved at depth 0, adding flows (0: never)")
	fs.IntVar(&o.workers, "workers", 0, "functions analysed at the same time (0: one per CPU; 1: one at a time). The result does not depend on it")
	fs.BoolVar(&o.numeric, "numeric-taint", false, "follow taint through numbers and bools (by default it stops there: they cannot carry an injection)")
	o.charTaint = true
	fs.Var((*charTaintValue)(o), "char-taint", "follow taint through one character read from a text and back into a text (default on when only Go is read; off with -numeric-taint)")
	fs.BoolVar(&o.verbose, "v", false, "print the time of each phase to stderr")
	fs.IntVar(&o.maxImpl, "max-implementations", model.DefaultMaxImplementations, "default limit of match: implementations")
	fs.Func("max-memory", "`size` (6GiB, 6GB, bytes; off) of the Go runtime's soft memory limit; default GOMEMLIMIT, else 1/4 of memory (at least 4GiB, or half if less)", func(v string) error {
		if _, _, err := parseMemorySize(v); err != nil {
			return err
		}
		o.maxMemory = v
		return nil
	})
	fs.Func("stop-memory", "`size` (6GiB, 6GB, bytes; off) of memory near which the run stops with a partial result and exit code 4 (default off)", func(v string) error {
		if _, err := parseStopMemory(v); err != nil {
			return err
		}
		o.stopMemory = v
		return nil
	})
	fs.IntVar(&o.passes, "max-passes", taint.DefaultOptions().MaxPasses, "maximum number of passes over the program while summaries change (when it is reached, the result is written and the exit code is 4: summary.incomplete)")
	fs.DurationVar(&o.timeout, "timeout", 0, "stop the analysis after this long, write what was found and exit with code 4 (summary.incomplete) (0: no limit)")
	fs.DurationVar(&o.funcTimeout, "func-timeout", taint.DefaultOptions().FuncTimeout, "stop the analysis of one function after this long (recorded as depth_limit; the result then depends on the machine's load)")
	fs.StringVar(&o.irFile, "ir", "", "analyse the neutral IR in this JSON Lines file (from an extractor of another language) instead of Go packages")
	fs.BoolVar(&o.passStats, "pass-stats", false, "add to stats how the summaries changed and grew in each pass and the unmodeled functions reached most (development)")
	fs.IntVar(&o.passStatsTop, "pass-stats-top", taint.DefaultOptions().PassStatsTop, "with -pass-stats: how many packages packages_top lists (0: all of them) (development)")
	fs.StringVar(&o.passStatsSort, "pass-stats-sort", "reanalyses", "with -pass-stats: what packages_top is ordered by: "+orList(passStatsSorts, false)+" (development)")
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
