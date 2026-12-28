package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// internalLimits are the limits that the environment sets for the tests of the cut of a function: there is no flag for them.
type internalLimits struct {
	budget         int           // RIVUS_INTERNAL_BUDGET: the work limit (0: the engine's default)
	depFuncTimeout time.Duration // RIVUS_INTERNAL_DEP_FUNC_TIMEOUT: -func-timeout of the functions of dependencies only (0: none)
	stopAfter      int           // RIVUS_INTERNAL_STOP_AFTER_FUNCS: the limit of the whole run is reached after this many analyses (0: none)
	stopAfterBuilt int           // RIVUS_INTERNAL_STOP_AFTER_FINDINGS: the same after this many findings are built (0: none)
	// RIVUS_INTERNAL_STOP_AFTER_STORED and _WRITTEN: the same after this many findings are written into the graph file and
	// into the JSON (0: none)
	stopAfterStored, stopAfterWritten int
	// RIVUS_INTERNAL_DEP_SINKS=1 collects the sinks inside dependencies too (taint.DependencySinks), with
	// RIVUS_INTERNAL_DEP_SINKS_LIMIT ways to them at most (0: the engine's default). For measuring; no flag.
	depSinks     bool
	depSinkLimit int
}

// readInternalLimits reads them, once for a run. A value that is not one is ignored and said in one line on w.
func readInternalLimits(getenv func(string) string, w io.Writer) internalLimits {
	var l internalLimits
	if v := getenv("RIVUS_INTERNAL_BUDGET"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			l.budget = n
		} else {
			fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_BUDGET: %q is not a number of 0 or more; ignored\n", v)
		}
	}
	if v := getenv("RIVUS_INTERNAL_DEP_FUNC_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 0 {
			l.depFuncTimeout = d
		} else {
			fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_DEP_FUNC_TIMEOUT: %q is not a duration of 0 or more; ignored\n", v)
		}
	}
	if v := getenv("RIVUS_INTERNAL_STOP_AFTER_FUNCS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			l.stopAfter = n
		} else {
			fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_STOP_AFTER_FUNCS: %q is not a number of 0 or more; ignored\n", v)
		}
	}
	if v := getenv("RIVUS_INTERNAL_STOP_AFTER_FINDINGS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			l.stopAfterBuilt = n
		} else {
			fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_STOP_AFTER_FINDINGS: %q is not a number of 0 or more; ignored\n", v)
		}
	}
	switch v := getenv("RIVUS_INTERNAL_DEP_SINKS"); v {
	case "", "0":
	case "1":
		l.depSinks = true
	default:
		fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_DEP_SINKS: %q is not 0 or 1; ignored\n", v)
	}
	if v := getenv("RIVUS_INTERNAL_DEP_SINKS_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			l.depSinkLimit = n
		} else {
			fmt.Fprintf(w, "rivus: RIVUS_INTERNAL_DEP_SINKS_LIMIT: %q is not a number of 0 or more; ignored\n", v)
		}
	}
	for name, to := range map[string]*int{"RIVUS_INTERNAL_STOP_AFTER_STORED": &l.stopAfterStored, "RIVUS_INTERNAL_STOP_AFTER_WRITTEN": &l.stopAfterWritten} {
		if v := getenv(name); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				*to = n
			} else {
				fmt.Fprintf(w, "rivus: %s: %q is not a number of 0 or more; ignored\n", name, v)
			}
		}
	}
	return l
}

// timeLeft is what the run's -timeout (0: no limit) leaves for another analysis after used; false when nothing is left.
func timeLeft(timeout, used time.Duration) (time.Duration, bool) {
	if timeout <= 0 {
		return timeout, true
	}
	left := timeout - used
	return left, left > 0
}

// analyze runs the pipeline (analyzeOnce). When the only functions that a limit stopped (the work limit, -func-timeout) are
// functions of dependencies, those are left out as a package declared with -body-replaced is and everything is analysed again:
// the partial summary of a stopped function is not used, and a call of it is the model's row or unmodeled_library_call. A later
// analysis that stops more functions of dependencies leaves those out too, up to report.MaxReanalysisRounds analyses in all; the
// last one that still stops new ones is incomplete (the reason is the limit). The whole run's -timeout is shared by the rounds.
func (o *analyzeOpts) analyze(patterns []string, extra ...*model.RuleSet) (*report.Report, error) {
	start := time.Now()
	limits := readInternalLimits(os.Getenv, os.Stderr)
	left := o.timeout
	var earlier [][]report.CutFunction
	dropped := map[string]bool{}
	// the analysis before the one that runs
	var prev *report.Report
	var prevOpts analyzeOpts
	for round := 1; ; round++ {
		oc := o.round()
		oc.dropFuncs = dropped
		oc.earlier = earlier
		oc.limits = limits
		oc.timeout = left
		rep, err := oc.analyzeOnce(patterns, extra...)
		if err != nil {
			return nil, err
		}
		if prev != nil && rep != nil && rep.Stats.MemoryStopped && rep.Stats.MemoryStoppedStage != stageTaint && rep.Stats.MemoryStoppedStage != stageWrite {
			// -stop-memory stopped this analysis before it analysed anything: the one before stands, with what it found
			prev.MarkMemoryStopped(rep.Stats.MemoryStoppedStage)
			// its line is the one the last guard counts from: the writings end at their times counted from it
			prevOpts.memStop = oc.memStop
			o.adopt(prevOpts, prev, earlier[:len(earlier)-1])
			if o.afterRead != nil && o.graphPath != "" {
				// the file says of its run what the report says
				if err := o.writeFindings(prev); err != nil {
					return nil, err
				}
			}
			return prev, nil
		}
		if prev != nil && rep != nil && rep.Costed != nil {
			rep.Costed.Keep(prev.Costed)
		}
		var next []report.CutFunction
		if rep != nil { // an index without the flow layer has no report
			next = reanalysisCuts(rep, oc.cuts, dropped)
		}
		var more bool
		left, more = timeLeft(o.timeout, time.Since(start))
		if next == nil || round >= report.MaxReanalysisRounds || !more || o.irFile == "-" {
			o.adopt(oc, rep, earlier)
			return rep, nil
		}
		prev, prevOpts = rep, oc
		earlier = append(earlier, next)
		for _, c := range next {
			dropped[c.Func] = true
		}
		fmt.Fprintf(os.Stderr, "rivus: %d function(s) of dependencies were stopped by a limit; analysing again without their bodies (analysis %d of at most %d)\n", len(next), round+1, report.MaxReanalysisRounds)
	}
}

// adopt ends analyze with the analysis that was run with last and made rep: o takes what that run wrote (its run state,
// and the limits it ran under), and rep what the analyses before it left out. The settings of o stay as they were.
func (o *analyzeOpts) adopt(last analyzeOpts, rep *report.Report, earlier [][]report.CutFunction) {
	o.runState, o.commonRun, o.limits = last.runState, last.commonRun, last.limits
	if rep != nil && len(earlier) > 0 {
		finishReanalysis(rep, last.cuts, earlier)
	}
}

// reanalysisCuts are the functions of dependencies to leave out of another analysis, nil when the analysis is to stand: it was
// incomplete for something else than the work limit and -func-timeout, a function of the project was stopped, or nothing new is left
// to leave out. Something else (an unread package, no convergence, the run's -timeout) makes the result incomplete whatever another
// analysis does, so what was found stands, with the partial summaries of the stopped functions.
func reanalysisCuts(rep *report.Report, cuts []report.CutFunction, dropped map[string]bool) []report.CutFunction {
	for _, r := range rep.Summary.IncompleteReasons {
		if r != report.ReasonBudget && r != report.ReasonFuncTimeout {
			return nil
		}
	}
	var out []report.CutFunction
	for _, c := range cuts {
		if !c.Dependency || c.Limit == "run_timeout" || c.Limit == "memory_stop" {
			return nil
		}
		if !dropped[c.Func] {
			out = append(out, c)
		}
	}
	return out
}

// finishReanalysis puts into the report of the last analysis what the earlier ones left out: summary.reanalysis, the functions in
// summary.functions_cut (treated_as), and the reason func_timeout when the clock stopped one of them.
func finishReanalysis(rep *report.Report, last []report.CutFunction, earlier [][]report.CutFunction) {
	rep.Summary.Reanalysis = report.ReanalysisOf(earlier)
	all := append([]report.CutFunction(nil), last...)
	for _, e := range earlier {
		all = append(all, report.Treated(e)...)
	}
	rep.Summary.FunctionsCut = report.FunctionsCutFrom(all)
	rep.AddReanalysisReasons(earlier)
	if rep.Summary.Reanalysis != nil {
		fmt.Fprintf(os.Stderr, "rivus: analysed %d times; left out the functions of dependencies that a limit stopped: summary.reanalysis\n", rep.Summary.Reanalysis.Rounds)
	}
}
