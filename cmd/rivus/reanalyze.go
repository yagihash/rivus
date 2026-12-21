package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// internalBudget is the work limit that RIVUS_INTERNAL_BUDGET sets (0: the engine's default). There is no flag for it; the tests of
// the cut of a function use it.
func internalBudget() int {
	n, _ := strconv.Atoi(os.Getenv("RIVUS_INTERNAL_BUDGET"))
	if n < 0 {
		return 0
	}
	return n
}

// analyze runs the pipeline (analyzeOnce). When the only functions that a limit stopped (the work limit, -func-timeout) are
// functions of dependencies, those are left out as a package declared with -body-replaced is and everything is analysed again:
// the partial summary of a stopped function is not used, and a call of it is the model's row or unmodeled_library_call. A later
// analysis that stops more functions of dependencies leaves those out too, up to report.MaxReanalysisRounds analyses in all; the
// last one that still stops new ones is incomplete (the reason is the limit). The whole run's -timeout is shared by the rounds.
func (o *analyzeOpts) analyze(patterns []string, extra ...*model.RuleSet) (*report.Report, error) {
	start := time.Now()
	var earlier [][]report.CutFunction
	dropped := map[string]bool{}
	for round := 1; ; round++ {
		oc := *o
		oc.dropFuncs = dropped
		oc.earlier = earlier
		if o.timeout > 0 && round > 1 {
			oc.timeout = o.timeout - time.Since(start)
		}
		rep, err := oc.analyzeOnce(patterns, extra...)
		if err != nil {
			return nil, err
		}
		var next []report.CutFunction
		if rep != nil { // an index without the flow layer has no report
			next = reanalysisCuts(rep, oc.cuts, dropped)
		}
		if next == nil || round >= report.MaxReanalysisRounds || (o.timeout > 0 && time.Since(start) >= o.timeout) || o.irFile == "-" {
			*o = oc
			o.dropFuncs, o.earlier = nil, nil
			if rep != nil && len(earlier) > 0 {
				finishReanalysis(rep, oc.cuts, earlier)
			}
			return rep, nil
		}
		earlier = append(earlier, next)
		for _, c := range next {
			dropped[c.Func] = true
		}
		fmt.Fprintf(os.Stderr, "rivus: %d function(s) of dependencies were stopped by a limit; analysing again without their bodies (analysis %d of at most %d)\n", len(next), round+1, report.MaxReanalysisRounds)
	}
}

// reanalysisCuts are the functions of dependencies to leave out of another analysis, nil when the analysis is to stand: it was
// stopped on something else than the work limit and -func-timeout, a function of the project was stopped, or nothing new is left to
// leave out.
func reanalysisCuts(rep *report.Report, cuts []report.CutFunction, dropped map[string]bool) []report.CutFunction {
	for _, r := range rep.Summary.IncompleteReasons {
		if r != report.ReasonBudget && r != report.ReasonFuncTimeout {
			return nil
		}
	}
	var out []report.CutFunction
	for _, c := range cuts {
		if !c.Dependency || c.Limit == "run_timeout" {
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
