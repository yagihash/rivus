package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/runlimit"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// analyzeOnce runs the whole pipeline once. extra rule sets are added to the ones
// loaded from the flags.
func (o *analyzeOpts) analyzeOnce(patterns []string, extra ...*model.RuleSet) (rep *report.Report, err error) {
	if err := enumFlags["pass-stats-sort"].check(o.passStatsSort); err != nil {
		return nil, err
	}
	stopBytes, err := parseStopMemory(o.stopMemory)
	if err != nil {
		return nil, err
	}
	var stop *memoryStop
	if stopBytes > 0 {
		stop = newMemoryStop(stopBytes)
		defer stop.cancel()
	}
	ml, err := applyMemoryLimit(softLimitFor(stopBytes, o.maxMemory, os.Getenv("GOMEMLIMIT")))
	if err != nil {
		return nil, err
	}
	o.memLimit = ml
	if stop != nil {
		defer stop.releaseSoftLimit()()
	}
	mon := startMemMonitor(stop)
	defer mon.stop()
	phase := o.phaseTimer(mon)
	lastguard.Outside()
	guardStage(stop, "load")
	depSet, err := o.depDepthSet(patterns)
	if err != nil {
		return nil, err
	}
	if depSet != nil {
		extra = append(extra[:len(extra):len(extra)], depSet)
	}
	rules, err := o.loadRulesBeforeRead(extra...)
	if err != nil {
		return nil, err
	}
	if o.onRules != nil {
		o.onRules(rules)
	}
	noteUnscopedSanitizers(os.Stderr, rules)
	if err := o.categories.check(rules); err != nil {
		return nil, err
	}
	o.memStop = stop
	defer o.recoverStopped(&rep, &err)
	// The stages before the analysis (extract and load). Their steps stay in the body of analyzeOnce, and only the ones that
	// can take long and do not look at -stop-memory are handed to aside, each by itself (the read does it in loadGo): as
	// one function that returns what they make, or as one closure around all of them, they make the summaries of the
	// analysis of rivus by itself grow past its clock.
	goir.ResetCallgraphTime()
	o.listsUnmatched = true
	l, err := o.read(patterns, rules, phase)
	// the places at which -stop-memory ends the run before the analysis (memstage.go). It is also why a read can fail, but
	// not why every read fails: the error is said, or the stop would hide it (context.Canceled is the stop's own)
	if err != nil && stop.fired() && !errors.Is(err, context.Canceled) {
		fmt.Fprint(os.Stderr, errorLine(fmt.Errorf("the reading of the code had failed when the run was stopped (the stop itself can be why): %w", err)))
	}
	stop.checkpoint()
	if err != nil {
		return nil, err
	}
	if o.verbose {
		if d := goir.CallgraphTime(); d > 0 {
			fmt.Fprintf(os.Stderr, "rivus: ir: callgraph %v (included in the ir phase above)\n", d.Round(time.Millisecond))
		}
	}
	// what the rule files declare is not read: the functions go before the sites and the graph see them, and the
	// packages that are listed as analysed
	stop.enter(stageLoad)
	guardStage(stop, "analyze: prepare")
	stop.checkpoint()
	src := l.source()
	if err := checkReceivedFields(src.Header(), rules); err != nil {
		return nil, err
	}
	subtypes := expandSubtypes(rules, src)
	left := countLeftOut(src, l.texts, rules) // before any body is dropped
	replaced := dropReplacedBodies(src, rules, os.Stderr)
	dropped := dropFunctions(src, o.dropFuncs)
	if replaced.count() > 0 || dropped > 0 {
		// what only the code that was left out reached is left out too: it is what the extractor that is told not to
		// read the package makes (the instances of generic functions and the wrappers that the code made, the packages
		// that only it imports). Nothing the project reaches is lost
		ir.PruneDepsOf(src)
	}
	// the functions are final here: the readers get them from the source
	// The graph drops the IR as it is built: what was analysed is listed first.
	packages := l.packages(src)
	noteNotBuiltin(os.Stderr, src, rules)
	// The sites read the IR, and the graph drops it as it is built.
	rowReplaced := dropRowReplacedBodies(src, rules, left.counts, os.Stderr)
	phase("prep")
	stop.checkpoint()
	// Enumerate resolves the calls of function values first; done here, it is its own phase (the second call does nothing)
	guardStage(stop, "analyze: resolve")
	resolveAside(&o.common, src)
	phase("valuecalls")
	stop.checkpoint()
	guardStage(stop, "analyze: sites")
	st := enumerateAside(&o.common, src, l.texts, rules)
	// the sinks inside dependencies are listed while there is IR to read (the graph drops it)
	var depSites *sites.Result
	if o.limits.depSinks {
		depSites = enumerateDepSinksAside(&o.common, src, l.texts, rules)
	}
	phase("sites")
	stop.checkpoint()
	if l.withoutNone != nil {
		expandSubtypes(l.withoutNone, src)
	}
	unmatched := unmatchedRules(src, rules.Sets, userRuleSet, left.names, l.typeFacts, l.withoutNone, slices.Concat(rules.Expansions, subtypes))
	noteUnmatchedRules(os.Stderr, unmatched)
	noteUnloadedExtends(os.Stderr, rules, unmatched)
	var bodies map[string]string
	if o.afterRead != nil {
		bodies = bodyHashes(l, src)
	}
	guardStage(stop, "analyze: graph")
	graph, err := sg.BuildConsumingContext(stop.context(), src)
	stop.checkpoint()
	if err != nil {
		return nil, err
	}
	phase("graph")
	stop.checkpoint()
	if o.verbose {
		noteSpill(os.Stderr, l.disk)
		for _, d := range l.moreDisks {
			noteSpill(os.Stderr, d)
		}
	}
	opts := taint.DefaultOptions()
	opts.K = o.k
	opts.KGiven = o.kSet
	opts.DepK = o.depDepth()
	opts.Timeout = o.timeout
	if stop != nil {
		opts.MemoryStop = &stop.Flag
		opts.MemoryStopAt = stop.reachedAt
	}
	opts.FuncTimeout = o.funcTimeout
	if o.limits.budget > 0 {
		opts.Budget = o.limits.budget
	}
	opts.DepFuncTimeout = o.limits.depFuncTimeout
	o.limits.stopAfterFuncsOf(&opts, stop)
	o.limits.stopAfterFindingsOf(&opts, stop)
	guardFindings(&opts, stop)
	opts.MaxPasses = o.passes
	opts.NumericTaint = o.numeric
	opts.CharTaint = o.charTaintOn(o.knownLangs())
	if o.charTaint && o.charTaintSet && o.numeric {
		fmt.Fprintln(os.Stderr, "rivus: -char-taint does nothing with -numeric-taint (which follows every number)")
	}
	opts.Workers = o.workers
	opts.PassStats = o.passStats
	opts.PassStatsTop = o.passStatsTop
	opts.PassStatsSort = o.passStatsSort
	opts.FlowStops = o.flowStops
	opts.FuncCosts = o.funcCosts
	opts.TraceElement = o.traceElement
	opts.SCCCoarsenN = o.sccCoarsen
	if o.verbose {
		opts.SlowThreshold = 300 * time.Millisecond
		opts.SlowFunc = func(fn string, d, cpu time.Duration, outputs, roots int) {
			// cpu: the thread's own CPU time over the same span (0: no clock on this system); wall time swells with the collector
			fmt.Fprintf(os.Stderr, "rivus: slow function %s: %v (cpu %v, %d outputs, %d roots)\n", fn, d.Round(time.Millisecond), cpu.Round(time.Millisecond), outputs, roots)
		}
	}
	if o.afterRead != nil && o.structureOnly {
		guardStage(stop, "graphdb: write")
		if err := o.afterRead(l, rules, st, graph, bodies); err != nil {
			return nil, err
		}
		phase("graphdb")
		if o.verbose {
			mr := mon.stop()
			fmt.Fprintf(os.Stderr, "rivus: peak %d MB, live heap max %d MB, gc cpu %.3f\n", mr.PeakBytes>>20, mr.LiveHeapMaxBytes>>20, mr.GCCPUFraction)
		}
		return nil, nil
	}
	var res *taint.Result
	if o.cpuProf != "" {
		f, err := os.Create(o.cpuProf)
		if err != nil {
			return nil, err
		}
		pprof.StartCPUProfile(f)
		defer func() { pprof.StopCPUProfile(); f.Close() }()
		// A run that does not finish still leaves a usable profile.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		go func() {
			<-sig
			pprof.StopCPUProfile()
			f.Close()
			os.Exit(130)
		}()
	}
	if o.lockProf != "" {
		runtime.SetMutexProfileFraction(5)
		runtime.SetBlockProfileRate(1000)
	}
	stop.enter(stageTaint)
	if depSites != nil {
		opts.DependencySinks = &taint.DependencySinks{Sites: depSites, Limit: cmp.Or(o.limits.depSinkLimit, taint.DefaultDependencySinkLimit)}
	}
	eng := taint.New(graph, l.texts, st, rules, opts)
	eng.SetLoadErrors(l.loadErrors())
	// Internal, for the measurement of a large component: its summaries after each round (no flag, not in -h)
	if d := os.Getenv("RIVUS_INTERNAL_SUMMARY_DUMP_EACH_ITER"); d != "" {
		eng.SetIterationDump(d)
	}
	if o.timeout > 0 {
		o.deadline = time.Now().Add(o.timeout)
	}
	lastguard.Analyzing(o.timeout)
	guardStage(stop, "analyze: taint")
	res = eng.Run()
	if o.verbose && opts.DependencySinks != nil {
		fmt.Fprintf(os.Stderr, "rivus: %d ways to sinks inside dependencies (limit %d)\n", res.DependencySinkReaches, opts.DependencySinks.Limit)
	}
	if res.DependencySinksOverLimit {
		limit := opts.DependencySinks.Limit
		// the first run has what is left of -timeout taken from it, and the engine of it is let go
		opts.DependencySinks = nil
		if o.timeout > 0 {
			opts.Timeout = max(time.Until(o.deadline), time.Nanosecond)
		}
		eng = taint.New(graph, l.texts, st, rules, opts)
		eng.SetLoadErrors(l.loadErrors())
		res = eng.Run()
		res.NoteDependencySinksGivenUp(limit)
	}
	lastguard.Outside()
	guardStage(stop, "report: build findings")
	if res.Stats.MemoryStopped {
		res.Stats.MemoryStoppedStage = stop.firedStage()
		if res.Stats.MemoryStoppedStage == "" || res.Stats.MemoryStoppedStage == stageLoad {
			// the limit was reached between the last look of the load stage and the engine's first one
			res.Stats.MemoryStoppedStage = stageTaint
			stop.firedAt.Store(stageTaint)
		}
		stop.say(false)
	}
	if res.FindingsNotBuilt > 0 {
		fmt.Fprint(os.Stderr, findingsNotBuiltNote(res.FindingsNotBuilt))
	}
	o.extractMetrics.fill(&res.Stats)
	if o.afterRead != nil {
		// With the flow layer the graph is written after the analysis: what it followed at the calls of function values is
		// put in the graph in one place (FuncValues), and nowhere else
		guardStage(stop, "graphdb: write")
		eng.FuncValues().Apply(graph)
		if err := o.afterRead(l, rules, st, graph, bodies); err != nil {
			return nil, err
		}
		phase("graphdb")
		guardStage(stop, "report: build findings")
	}
	// Internal, for the check that the graph has what the analysis followed (no flag, not in -h)
	if p, from := tracedCallsFile(); p != "" {
		if err := writeTracedCalls(p, graph, eng); err != nil {
			fmt.Fprintf(os.Stderr, "rivus: %s: %v\n", from, err)
		}
	}
	// Internal, for the check that the graph does not change: the summaries of every function, one line each (no flag, not in -h)
	if p := os.Getenv("RIVUS_INTERNAL_SUMMARY_DUMP"); p != "" {
		if f, err := os.Create(p); err != nil {
			fmt.Fprintf(os.Stderr, "rivus: RIVUS_INTERNAL_SUMMARY_DUMP: %v\n", err)
		} else {
			if err := eng.WriteSummaryDump(f); err != nil {
				fmt.Fprintf(os.Stderr, "rivus: RIVUS_INTERNAL_SUMMARY_DUMP: %v\n", err)
			}
			f.Close()
		}
	}
	if ts := l.testsSkipped(); ts != nil {
		// the directories that were not read are not tests: they are in summary.skipped_dirs, not here
		stats := *ts
		stats.SkippedDirs, stats.SkippedDirNames = 0, nil
		stats.OutsideBuildFiles, stats.OutsideBuildFileNames = 0, nil
		if !stats.Empty() || len(stats.Notes) > 0 {
			res.Stats.TestsSkipped = &stats
		}
		if !ts.Empty() {
			fmt.Fprintf(os.Stderr, "rivus: %s\n", ts.Describe())
		}
		for _, n := range ts.Notes {
			fmt.Fprintf(os.Stderr, "rivus: %s\n", n)
		}
	}
	phase("taint")
	if o.verbose {
		fmt.Fprintf(os.Stderr, "rivus: %d distinct strings in the elements\n", taint.InternedStrings())
		if m := o.extractMetrics; m.irBytes > 0 {
			fmt.Fprintf(os.Stderr, "rivus: extractor: %s\n", m.summary())
		}
		for _, l := range o.extractMetrics.langs {
			for _, line := range l.Lines() {
				fmt.Fprintf(os.Stderr, "rivus: extract: %s\n", line)
			}
		}
	}
	if o.lockProf != "" {
		for _, n := range []string{"mutex", "block"} {
			if f, err := os.Create(o.lockProf + "." + n); err == nil {
				pprof.Lookup(n).WriteTo(f, 0)
				f.Close()
			}
		}
	}
	if o.memProf != "" {
		if f, err := os.Create(o.memProf); err == nil {
			pprof.Lookup("allocs").WriteTo(f, 0)
			f.Close()
		}
	}
	var excluded []report.CategoryExcluded
	res.Findings, excluded = o.categories.filter().Apply(res.Findings)
	res.CheckedFlows = o.categories.filter().ApplyChecked(res.CheckedFlows)
	unused := unusedChecks(rules.Sets, res.AppliedChecks, unmatched)
	noteUnusedChecks(os.Stderr, unused)
	unmatched = append(unmatched, unused...)
	sortUnmatched(unmatched)
	rep = report.Build(packages, l.loadErrors(), st, res, rules)
	rep.FlowStopsMeasured = o.flowStops
	if o.funcCosts {
		rep.Costed = report.CostedOf(res, rules)
	}
	rep.Summary.CategoriesExcluded = excluded
	rep.Summary.UnmatchedRules = unmatched
	noteBodiesReplaced(o.packSummary, replaced.packages, replaced.types)
	rep.Summary.Packs = o.packSummary
	rep.Summary.Untrusted = o.untrusted
	rep.Summary.Isolation = o.rustIsolation
	rep.Summary.Extractor = o.extractorSummary()
	rep.Summary.MemoryLimitBytes = o.memLimit.Bytes
	rep.Summary.MemoryLimitSource = o.memLimit.Source
	rep.Summary.MemoryLimitNote = o.memLimit.Note
	mr := mon.stop()
	rep.Summary.MemoryPeakBytes = mr.PeakBytes
	rep.Summary.LiveHeapMaxBytes = mr.LiveHeapMaxBytes
	rep.Summary.MemoryPhases = o.memPhases
	if o.memLimit.Bytes > 0 {
		exceeded := memoryExceeded(mr.PeakBytes, o.memLimit.Bytes)
		rep.Summary.MemoryLimitExceeded = &exceeded
	}
	rep.Summary.GCCPUFraction = &mr.GCCPUFraction
	rep.Summary.BodyReplacedPackages = replaced.packages
	rep.Summary.BodyReplacedTypes = replaced.types
	rep.Summary.BodyReplacedUnmatched = replaced.unmatched
	rep.Summary.ReplacedBodies = rowReplaced
	rep.Summary.AccessPathDepth = &report.AccessPathDepth{Project: o.k, Dependency: o.depDepth()}
	if fs := report.FunctionsSkippedOf(l.ir.FnSkipped); fs != nil {
		rep.Summary.FunctionsSkipped = fs
		fmt.Fprintf(os.Stderr, "rivus: %d functions could not be read by the extractor and were skipped (%d of the project, %d of dependencies): summary.functions_skipped\n", fs.Functions, fs.Project, fs.Dependencies)
	}
	o.cuts = report.CutFunctionsOf(res.Uncertainties)
	for i := range o.cuts {
		if c := &o.cuts[i]; c.Dependency {
			has := rules.HasModel(c.Func)
			c.HasModel = &has
		}
	}
	if fc := report.FunctionsCutFrom(o.cuts); fc != nil {
		rep.Summary.FunctionsCut = fc
		fmt.Fprint(os.Stderr, functionsCutNote(fc))
	}
	if fu := report.FunctionsUnfinishedOf(res.Unfinished); fu != nil {
		rep.Summary.FunctionsUnfinished = fu
		fmt.Fprint(os.Stderr, functionsUnfinishedNote(fu))
	}
	// text handled char by char in the code of the project: a flow may have stopped there (the line is stable: scripts read it)
	if n := projectCharReadFunctions(res.NumericStops); n > 0 {
		fmt.Fprintf(os.Stderr, "rivus: %d functions stopped a flow at per-character reads: summary.numeric_stops\n", n)
	}
	o.addRunSummary(rep, l, rules, replaced)
	rep.Target = o.target(o.irFile != "")
	rep.AddReanalysisReasons(o.earlier)
	if o.afterRead != nil && o.graphPath != "" {
		guardStage(stop, "graphdb: write")
		if err := o.writeFindings(rep); err != nil {
			return nil, err
		}
	}
	if fs := rep.Summary.FunctionsSkipped; fs != nil && fs.Project > 0 {
		// the last line of the run: the code of the project is not all in the analysis, and a flow through these functions is not seen
		fmt.Fprintf(os.Stderr, "rivus: WARNING: %d function(s) of the project were skipped (the extractor could not read them): flows through them are not seen; see summary.functions_skipped\n", fs.Project)
	}
	return rep, nil
}

// recoverStopped is deferred by analyzeOnce: it makes a panic that stopped the run into its report (endStopped).
func (o *analyzeOpts) recoverStopped(rep **report.Report, err *error) {
	if r := recover(); r != nil {
		*rep, *err = o.endStopped(r), nil
	}
}

// addRunSummary adds to the summary of rep what the run read and what it left unread, and says on stderr what of it the
// user has to know.
func (o *analyzeOpts) addRunSummary(rep *report.Report, l *loaded, rules *model.Rules, replaced replacedByDeclarations) {
	rep.Summary.BodyReplacedIgnored = o.declIgnored
	rep.Summary.DepDirs = sortedUnique(o.depDirs)
	if l.gossa != nil {
		rep.Summary.UnverifiedVersions = rules.UnverifiedVersions(l.gossa.ModuleVersions, "go.mod")
		rep.Summary.GoVersion = report.CheckGoVersion(gossa.VerifiedGo, l.gossa.MainModule, l.gossa.GoVersions)
		if w := goVersionWarning(rep.Summary.GoVersion, l.gossa.MainModule); w != "" {
			fmt.Fprintln(os.Stderr, w)
		}
	}
	if o.readDart() {
		d, err := dartVersionOf(o.dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "rivus: the sdk constraint of the Dart package is not compared with the Dart this rivus was verified with: %v\n", err)
		}
		rep.Summary.DartVersion = d
		if w := dartVersionWarning(d); w != "" {
			fmt.Fprintln(os.Stderr, w)
		}
	}
	rep.Summary.UnverifiedVersions = append(rep.Summary.UnverifiedVersions, o.unverifiedFromLocks(rules)...)
	sort.SliceStable(rep.Summary.UnverifiedVersions, func(i, j int) bool {
		return rep.Summary.UnverifiedVersions[i].Package < rep.Summary.UnverifiedVersions[j].Package
	})
	if len(o.skipped) > 0 {
		if rep.Summary.Unread == nil {
			rep.Summary.Unread = &report.Unread{Top: []report.UnreadPackage{}}
		}
		rep.Summary.Unread.SkippedLanguages = append([]report.SkippedLanguage(nil), o.skipped...)
	}
	if ts := l.testsSkipped(); ts != nil {
		if ts.SkippedDirs > 0 {
			rep.Summary.SkippedDirs = &report.SkippedDirs{Total: ts.SkippedDirs, Examples: ts.SkippedDirNames}
		}
		if ts.OutsideBuildFiles > 0 {
			rep.Summary.OutsideConfiguration = &report.OutsideConfiguration{Files: ts.OutsideBuildFiles, Examples: ts.OutsideBuildFileNames}
		}
	}
	rep.Summary.ClosedWorld = report.ClosedWorldOf(l.ir.ClosedWorldCalls, l.ir.ClosedWorldDoubted, l.loadErrors(), l.testsSkipped(), o.noDeps, len(replaced.packages), len(replaced.types), len(l.depsNotRead()))
	rep.Summary.DependenciesNotRead = l.depsNotRead()
	if u := rep.Summary.Unread; u != nil && u.Packages > 0 {
		// the exit code stays 0 (a flag for it is a decision of its own): a result without the packages that
		// did not build must not look like the analysis of all of them
		names := make([]string, 0, 3)
		for i, p := range u.Top {
			if i == 3 {
				break
			}
			names = append(names, fmt.Sprintf("%s (%d)", p.Package, p.Functions))
		}
		// the kinds that have a sentence of their own below: the sentence about a type error is not about them
		specific := func(why string) bool {
			for _, pre := range []string{ir.DependencyNotAllowedPrefix, ir.DependencyNotLinkedPrefix, ir.DependencyNotReadPrefix, ir.PackageConfigMissingPrefix, ir.PackageConfigOldPrefix} {
				if strings.HasPrefix(why, pre) {
					return true
				}
			}
			return false
		}
		allSpecific := len(u.Top) == u.Packages
		for _, p := range u.Top {
			allSpecific = allSpecific && specific(p.Why)
		}
		if !allSpecific {
			fmt.Fprintf(os.Stderr, "rivus: %d package(s) or file(s) were read and not built (a type error in them or in a package they import), or read on a syntax tree that the analyzer recovered (a syntax error: a declaration may be missing); %d function(s) of them are not analysed: %s; see summary.unread\n",
				u.Packages, u.Functions, strings.Join(names, ", "))
		}
		for _, p := range u.Top {
			if strings.HasPrefix(p.Why, ir.PackageConfigMissingPrefix) || strings.HasPrefix(p.Why, ir.PackageConfigOldPrefix) {
				fmt.Fprintf(os.Stderr, "rivus: the Dart package %s is not prepared (package_config.json is not there, or old): the imports of other packages do not resolve, so its dependencies are not read; run `dart pub get` in it (rivus does not run it); see summary.unread\n", p.Package)
				break
			}
		}
		for _, p := range u.Top {
			if strings.HasPrefix(p.Why, ir.DependencyNotAllowedPrefix) {
				fmt.Fprintf(os.Stderr, "rivus: a dependency (%s) is outside the places that are trusted (the project, the pub cache, the SDKs), so it is not read and its functions are not analysed; -allow-deps-under <its parent directory> reads it\n", p.Package)
				break
			}
		}
		// one line for each import (a file may have several), from load_errors: summary.unread keeps only the top ten
		for _, e := range rep.LoadErrors {
			if e.Unread && strings.HasPrefix(e.Message, ir.DependencyNotReadPrefix) {
				fmt.Fprintf(os.Stderr, "rivus: %s imports a file by a relative path or a file: URI (%s), which is not read, so the calls to it are not followed; import it by a package: URI; see summary.unread\n", e.Package, notReadImport(e.Message))
			}
		}
		for _, p := range u.Top {
			if strings.HasPrefix(p.Why, ir.DependencyNotLinkedPrefix) {
				fmt.Fprintf(os.Stderr, "rivus: a dependency (%s) is not read as the calls to it name it (not resolved to a package: URI, or another version of it is read in the same tree), so its functions are not analysed; point -C at one package, or run `dart pub get` in each package\n", p.Package)
				break
			}
		}
	}
}

// writeFindings puts the findings of rep and the state of its run into the graph file, in place of what it has of them. A
// limit of the run that is reached while they are written leaves the rest of them out, which rep and the file then say.
func (o *analyzeOpts) writeFindings(rep *report.Report) error {
	gate, done := o.writeGate(o.limits.stopAfterStored, runlimit.StoreWithin)
	defer done()
	g := &graphdb.Findings{Findings: rep.Findings, Flags: o.categories.recorded()}
	record := func() {
		g.Uncertainties = rep.Uncertainties
		g.Run = graphdb.Run{Incomplete: rep.Summary.Incomplete, IncompleteReasons: rep.Summary.IncompleteReasons, Target: rep.Target, Stats: rep.Stats}
	}
	record()
	if gate != nil {
		g.Next = func(written int) bool {
			stop, byMemory := gate()
			if !stop {
				return true
			}
			c := report.Cut{Dest: "the graph file", Written: written, Total: len(rep.Findings), ByMemory: byMemory, Stage: stageWrite}
			rep.MarkCut(c)
			fmt.Fprintf(os.Stderr, "rivus: %s (exit code %d)\n", c.Note(), exitIncomplete)
			o.unstored = c.Total - c.Written
			record()
			return false
		}
	}
	return graphdb.WriteFindings(o.graphPath, g)
}

// read loads the code (the Go packages, the IR of an extractor, or a stream of IR) and makes the IR of it, then adds the packs that
// the program uses to rules (finishRules).
func (o *analyzeOpts) read(patterns []string, rules *model.Rules, phase func(string)) (*loaded, error) {
	if err := o.startReplacing(); err != nil {
		return nil, err
	}
	l, err := o.readCode(patterns, rules, phase)
	if err != nil {
		return nil, err
	}
	if err := o.finishRules(l, rules); err != nil {
		return nil, err
	}
	return l, nil
}

func (o *analyzeOpts) readCode(patterns []string, rules *model.Rules, phase func(string)) (*loaded, error) {
	if err := o.checkAllowDepsUnder(); err != nil {
		return nil, err
	}
	if o.irFile != "" {
		if err := o.checkOwnPackages(nil, true); err != nil {
			return nil, err
		}
		read := readIR
		if o.irSpill {
			read = readIRSpill
		}
		l, err := read(o.irFile, o.memStop)
		if err != nil {
			return nil, err
		}
		phase("ir")
		return l, nil
	}
	langs, err := o.languages()
	if err != nil {
		return nil, err
	}
	if err := o.checkOwnPackages(langs, false); err != nil {
		return nil, err
	}
	if err := o.checkInputPaths(langs, patterns); err != nil {
		return nil, err
	}
	if len(langs) != 1 || langs[0] != langGo {
		l, err := o.loadLangs(langs, patterns, rules)
		if err != nil {
			return nil, err
		}
		phase("load")
		return l, nil
	}
	l, err := o.loadGo(patterns, rules)
	if err != nil {
		return nil, o.withProjectHint(err)
	}
	o.extractMetrics.addGo(l)
	if err := o.emptyError(langs, map[string]int{langGo: l.gossa.TargetFiles}, l.gossa.TestFilesSkipped, patterns, loadMessages(l)); err != nil {
		return nil, err
	}
	phase("ir")
	return l, nil
}

// phaseTimer returns a function that prints the time since the previous call (-verbose). The time is taken before the
// collection that measures the heap, so that the forced collection is not in it. mon, when given, adds the peak, the largest
// live heap and the share of the collector so far. With or without -verbose, each call also records the phase's peak memory in
// o.memPhases (summary.memory_phases), a list that phaseTimer resets.
func (o *analyzeOpts) phaseTimer(mon *memMonitor) func(string) {
	last := time.Now()
	o.memPhases = nil
	return func(name string) {
		if mon != nil {
			pk := mon.takePhasePeak()
			o.memPhases = append(o.memPhases, report.MemoryPhase{Phase: name, PeakBytes: pk})
		}
		if o.verbose {
			d := time.Since(last)
			var extra string
			if mon != nil {
				r := mon.snapshot()
				extra = fmt.Sprintf(", phase peak %d MB, peak %d MB, live max %d MB, gc %.3f", o.memPhases[len(o.memPhases)-1].PeakBytes>>20, r.PeakBytes>>20, r.LiveHeapMaxBytes>>20, r.GCCPUFraction)
			}
			// The live heap after a collection: what each phase leaves behind.
			var m runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m)
			fmt.Fprintf(os.Stderr, "rivus: %-10s %v  (heap %d MB%s)\n", name, d.Round(time.Millisecond), m.HeapAlloc>>20, extra)
		}
		last = time.Now()
	}
}

// analyzeCmd is "rivus analyze": its flags (analyzeFlags defines them, and runs nothing) and what it holds of them.
type analyzeCmd struct {
	o         analyzeOpts
	detail    *string
	withSites *bool
	db        *string
	cats      *categoryFlags
	batch     *string
}

func analyzeFlags(fs *flag.FlagSet) *analyzeCmd {
	c := &analyzeCmd{o: newAnalyzeOpts()}
	c.o.register(fs)
	c.detail = fs.String("detail", report.DetailSnippet, "level of detail: "+orList(report.DetailLevels, false))
	c.withSites = fs.Bool("sites", false, "also list the sites")
	c.db = fs.String("db", "", "also write the database file (what `rivus index -flow -db` writes: the structure layer with the calls that the analysis found in the cells of function values, and the findings of this run), from the same read: the analysis is not run twice")
	c.cats = &categoryFlags{}
	fs.StringVar(&c.cats.include, "categories", "", "report only the findings of these categories (names separated by commas, as the `category` of a finding; an unknown name is an error that lists the valid ones). The analysis is the same; summary.categories_excluded counts the findings that were left out")
	fs.StringVar(&c.cats.skip, "skip-categories", "", "report all the findings except those of these categories (names separated by commas; not with -categories). summary.categories_excluded counts the findings that were left out")
	c.batch = fs.String("batch", "", "analyse the directories that this JSON file lists, one after the other in this process, so that the load of the packages is shared (see analyze_batch.go); nothing else is given")
	describe(fs, "sites", flagInfo{Not: "output"})
	usual(fs, "detail", "sites", "categories", "skip-categories", "db")
	kind(fs, "enum:detail", "detail")
	diagnostic(fs, "batch")
	kind(fs, "file", "db", "batch")
	return c
}

func runAnalyze(args []string) error {
	return analyzeArgs(args, os.Stdout, flag.ExitOnError, nil)
}

// analyzeArgs is "rivus analyze args": the report goes to out. A batch (analyze_batch.go) runs it once for each directory,
// with the Go load that they share.
func analyzeArgs(args []string, out io.Writer, onError flag.ErrorHandling, session *gossa.Session) error {
	fs := flag.NewFlagSet("analyze", onError)
	c := analyzeFlags(fs)
	prepareFlags(fs, args)
	if err := fs.Parse(args); err != nil {
		return err
	}
	pats := c.o.takeArgs(fs, args)
	if *c.batch != "" {
		only := true
		fs.Visit(func(f *flag.Flag) { only = only && f.Name == "batch" })
		if session != nil || !only || fs.NArg() != 0 {
			return fmt.Errorf("-batch takes nothing but the file (the flags of each directory are in it)")
		}
		return runBatch(*c.batch, out)
	}
	c.o.session = session
	o, detail, withSites := &c.o, c.detail, c.withSites
	defer o.guardRun()()
	// What can be checked is checked before the analysis, which can take minutes.
	if err := c.cats.parse(); err != nil {
		return err
	}
	o.categories = c.cats
	if err := report.ValidDetail(*detail); err != nil {
		return err
	}
	if *withSites && *detail == report.DetailSummary {
		return fmt.Errorf("-sites cannot be combined with -detail summary: the summary leaves the sites out")
	}

	if gp := *c.db; gp != "" {
		if err := o.indexAfterRead(gp, pats); err != nil {
			return err
		}
	}
	return c.analyzeAndWrite(out, pats)
}

// indexAfterRead has the run write the database file of -db once the code is read.
func (o *analyzeOpts) indexAfterRead(gp string, pats []string) error {
	path, err := graphFile(gp, o)
	if err != nil {
		return err
	}
	started := time.Now()
	o.afterRead = o.graphIndexer(path, pats, started, func(g *graphdb.Counts) {
		fmt.Fprintf(os.Stderr, "rivus: wrote %s (%d functions, %d call sites, %d edges, %d sites, %d files read, %d ms)\n",
			path, g.Funcs, g.CallSites, g.Edges, g.Sites, g.Files, time.Since(started).Milliseconds())
	})
	return nil
}

// analyzeAndWrite runs the analysis of pats and writes its report to out, once the flags are checked and c.o is set up.
// It is apart from analyzeArgs to keep that function small: the work of rivus's analysis of its own code grows faster than
// the size of a function.
func (c *analyzeCmd) analyzeAndWrite(out io.Writer, pats []string) error {
	o, detail, withSites := &c.o, c.detail, c.withSites
	rep, err := o.analyze(pats)
	if err != nil {
		return err
	}
	hintShallowerDepth(os.Stderr, rep.Stats, o.k)
	if !*withSites {
		rep.Sites = nil
	}
	rep, err = rep.WithDetail(*detail)
	if err != nil {
		return err
	}
	guardStage(o.memStop, "report: write")
	if err := o.writeResult(lastguard.Output(out), rep); err != nil {
		return err
	}
	return incomplete(rep)
}
