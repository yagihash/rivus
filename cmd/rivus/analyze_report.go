package main

import (
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// buildReport makes the report of the run from what the analysis found in res, and stops mon to put its numbers in it.
func (o *analyzeOpts) buildReport(mon *memMonitor, packages []string, l *loaded, st *sites.Result, res *taint.Result, rules *model.Rules, unmatched []report.UnmatchedRule, replaced replacedByDeclarations, rowReplaced *report.ReplacedBodies) *report.Report {
	var excluded []report.CategoryExcluded
	res.Findings, excluded = o.categories.filter().Apply(res.Findings)
	res.CheckedFlows = o.categories.filter().ApplyChecked(res.CheckedFlows)
	o.bundles.rowNames().checks(res.CheckedFlows)
	unused := unusedChecks(rules.Sets, res.AppliedChecks, unmatched, o.bundles.rowNames())
	noteUnusedChecks(terminalStderr(), unused)
	unmatched = append(unmatched, unused...)
	sortUnmatched(unmatched)
	rep := report.Build(packages, l.loadErrors(), st, res, rules)
	rep.FlowStopsMeasured = o.flowStops
	if o.funcCosts {
		rep.Costed = report.CostedOf(res, rules)
	}
	rep.Summary.CategoriesExcluded = excluded
	rep.Summary.UnmatchedRules = unmatched
	rep.Summary.SignatureChecks = o.signatures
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
		sayf("rivus: %d functions could not be read by the extractor and were skipped (%d of the project, %d of dependencies): summary.functions_skipped\n", fs.Functions, fs.Project, fs.Dependencies)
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
		sayf("%s", functionsCutNote(fc))
	}
	if fu := report.FunctionsUnfinishedOf(res.Unfinished); fu != nil {
		rep.Summary.FunctionsUnfinished = fu
		sayf("%s", functionsUnfinishedNote(fu))
	}
	// text handled char by char in the code of the project: a flow may have stopped there (the line is stable: scripts read it)
	if n := projectCharReadFunctions(res.NumericStops); n > 0 {
		sayf("rivus: %d functions stopped a flow at per-character reads: summary.numeric_stops\n", n)
	}
	o.addRunSummary(rep, l, rules, replaced)
	rep.Target = o.target(o.irFile != "")
	rep.AddReanalysisReasons(o.earlier)
	return rep
}
