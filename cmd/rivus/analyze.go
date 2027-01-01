package main

import (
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
	o.scope = o.codeScope()
	rules, err := o.loadRulesBeforeRead(extra...)
	if err != nil {
		return nil, err
	}
	if o.onRules != nil {
		o.onRules(rules)
	}
	noteUnscopedSanitizers(terminalStderr(), rules)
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
		sayf("rivus: %v\n", fmt.Errorf("the reading of the code had failed when the run was stopped (the stop itself can be why): %w", err))
	}
	stop.checkpoint()
	if err != nil {
		return nil, err
	}
	if o.verbose {
		if d := goir.CallgraphTime(); d > 0 {
			sayf("rivus: ir: callgraph %v (included in the ir phase above)\n", d.Round(time.Millisecond))
		}
	}
	// what the rule files declare is not read: the functions go before the sites and the graph see them, and the
	// packages that are listed as analysed
	stop.enter(stageLoad)
	guardStage(stop, "analyze: prepare")
	stop.checkpoint()
	src := l.source()
	if err := checkReceivedFields(src.Header(), rules, o.bundles.rowNames()); err != nil {
		return nil, err
	}
	subtypes := expandSubtypes(rules, src)
	left := countLeftOut(src, l.texts, rules) // before any body is dropped
	replaced := dropReplacedBodies(src, rules, terminalStderr())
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
	noteNotBuiltin(terminalStderr(), src, rules)
	// The sites read the IR, and the graph drops it as it is built.
	rowReplaced := dropRowReplacedBodies(src, rules, left.counts, terminalStderr())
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
	nameUnmatched(unmatched, rules)
	noteUnmatchedRules(terminalStderr(), unmatched)
	noteUnloadedExtends(terminalStderr(), rules, unmatched)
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
		noteSpill(terminalStderr(), l.disk)
		for _, d := range l.moreDisks {
			noteSpill(terminalStderr(), d)
		}
	}
	opts := o.taintOptions(stop)
	if o.afterRead != nil && o.structureOnly {
		guardStage(stop, "graphdb: write")
		if err := o.afterRead(l, rules, st, graph, bodies); err != nil {
			return nil, err
		}
		phase("graphdb")
		if o.verbose {
			mr := mon.stop()
			sayf("rivus: peak %d MB, live heap max %d MB, gc cpu %.3f\n", mr.PeakBytes>>20, mr.LiveHeapMaxBytes>>20, mr.GCCPUFraction)
		}
		return nil, nil
	}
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
	res, err := o.runTaint(stop, opts, graph, l, st, depSites, rules, bodies, phase)
	if err != nil {
		return nil, err
	}
	o.noteTaint(l, res, phase)
	rep = o.buildReport(mon, packages, l, st, res, rules, unmatched, replaced, rowReplaced)
	if o.afterRead != nil && o.graphPath != "" && !l.noneRead() {
		guardStage(stop, "graphdb: write")
		if err := o.writeFindings(rep); err != nil {
			return nil, err
		}
	}
	if fs := rep.Summary.FunctionsSkipped; fs != nil && fs.Project > 0 {
		// the last line of the run: the code of the project is not all in the analysis, and a flow through these functions is not seen
		sayf("rivus: WARNING: %d function(s) of the project were skipped (the extractor could not read them): flows through them are not seen; see summary.functions_skipped\n", fs.Project)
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
			sayf("%s\n", w)
		}
	}
	if o.readDart() {
		d, err := dartVersionOf(o.dir)
		if err != nil {
			sayf("rivus: the sdk constraint of the Dart package is not compared with the Dart this rivus was verified with: %v\n", err)
		}
		rep.Summary.DartVersion = d
		if w := dartVersionWarning(d); w != "" {
			sayf("%s\n", w)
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
	rep.Summary.Unread = withModulesNotIncluded(rep.Summary.Unread, l)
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
	o.noteUnread(rep.Summary.Unread, rep.LoadErrors)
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
			sayf("rivus: %s (exit code %d)\n", c.Note(), exitIncomplete)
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
	o.readLangs = langs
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
			sayf("rivus: %-10s %v  (heap %d MB%s)\n", name, d.Round(time.Millisecond), m.HeapAlloc>>20, extra)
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
	fs := newFlagSet("analyze", onError)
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
	index := o.graphIndexer(path, pats, started, func(g *graphdb.Counts) {
		sayf("rivus: wrote %s (%d functions, %d call sites, %d edges, %d sites, %d files read, %d ms)\n",
			path, g.Funcs, g.CallSites, g.Edges, g.Sites, g.Files, time.Since(started).Milliseconds())
	})
	o.afterRead = func(l *loaded, rules *model.Rules, st *sites.Result, g *sg.Program, bodies map[string]string) error {
		if l.noneRead() {
			sayf("rivus: %v\n", newNothingReadError(path, l))
			return nil
		}
		return index(l, rules, st, g, bodies)
	}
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
	hintShallowerDepth(terminalStderr(), rep.Stats, o.k)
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
