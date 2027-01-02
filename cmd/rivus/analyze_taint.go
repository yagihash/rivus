package main

import (
	"cmp"
	"os"
	"runtime/pprof"
	"time"

	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// The stages of analyzeOnce from the engine to the report are functions of their own, each with only the values it needs:
// the work of rivus's analysis of its own code grows with the values that one function holds at once. A value that only
// one stage needs (the engine) does not go back to analyzeOnce.

// taintOptions is the options of the engine that the flags give.
func (o *analyzeOpts) taintOptions(stop *memoryStop) taint.Options {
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
		sayf("rivus: -char-taint does nothing with -numeric-taint (which follows every number)\n")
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
			sayf("rivus: slow function %s: %v (cpu %v, %d outputs, %d roots)\n", fn, d.Round(time.Millisecond), cpu.Round(time.Millisecond), outputs, roots)
		}
	}
	return opts
}

// runTaint runs the engine over graph, and then does what needs the engine itself: the graph file of o.afterRead and the
// dumps.
func (o *analyzeOpts) runTaint(stop *memoryStop, opts taint.Options, graph *sg.Program, l *loaded, st, depSites *sites.Result, rules *model.Rules, bodies map[string]string, phase func(string)) (*taint.Result, error) {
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
	res := eng.Run()
	if o.verbose && opts.DependencySinks != nil {
		sayf("rivus: %d ways to sinks inside dependencies (limit %d)\n", res.DependencySinkReaches, opts.DependencySinks.Limit)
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
		sayf("%s", findingsNotBuiltNote(res.FindingsNotBuilt))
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
			sayf("rivus: %s: %v\n", from, err)
		}
	}
	// Internal, for the self-analysis in CI: what each function adds to the work and the summaries (no flag, not in -h)
	if p := os.Getenv(funcSizesEnv); p != "" {
		if err := writeFuncSizes(p, eng.FuncSizes()); err != nil {
			sayf("rivus: %s: %v\n", funcSizesEnv, err)
		}
	}
	// Internal, for the check that the graph does not change: the summaries of every function, one line each (no flag, not in -h)
	if p := os.Getenv("RIVUS_INTERNAL_SUMMARY_DUMP"); p != "" {
		if f, err := os.Create(p); err != nil {
			sayf("rivus: RIVUS_INTERNAL_SUMMARY_DUMP: %v\n", err)
		} else {
			if err := eng.WriteSummaryDump(f); err != nil {
				sayf("rivus: RIVUS_INTERNAL_SUMMARY_DUMP: %v\n", err)
			}
			f.Close()
		}
	}
	return res, nil
}

// noteTaint puts what was read of the tests into the stats of res, ends the phase of the analysis, says what -verbose says
// of it and writes the profiles that are taken after it.
func (o *analyzeOpts) noteTaint(l *loaded, res *taint.Result, phase func(string)) {
	if ts := l.testsSkipped(); ts != nil {
		// the directories that were not read are not tests: they are in summary.skipped_dirs, not here
		stats := *ts
		stats.SkippedDirs, stats.SkippedDirNames = 0, nil
		stats.OutsideBuildFiles, stats.OutsideBuildFileNames = 0, nil
		if !stats.Empty() || len(stats.Notes) > 0 {
			res.Stats.TestsSkipped = &stats
		}
		if !ts.Empty() {
			sayf("rivus: %s\n", ts.Describe())
		}
		for _, n := range ts.Notes {
			sayf("rivus: %s\n", n)
		}
	}
	phase("taint")
	if o.verbose {
		sayf("rivus: %d distinct strings in the elements\n", taint.InternedStrings())
		if m := o.extractMetrics; m.irBytes > 0 {
			sayf("rivus: extractor: %s\n", m.summary())
		}
		for _, l := range o.extractMetrics.langs {
			for _, line := range l.Lines() {
				sayf("rivus: extract: %s\n", line)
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
}
