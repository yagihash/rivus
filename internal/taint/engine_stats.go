package taint

import "github.com/yagihash/rivus/internal/extractstats"

import "github.com/yagihash/rivus/internal/ir"

import "github.com/yagihash/rivus/internal/model"

// Stats describes a run.
type Stats struct {
	Functions  int  `json:"functions"`
	Passes     int  `json:"passes"`
	Converged  bool `json:"converged"`
	Reanalyses int  `json:"reanalyses"`
	// SpecValueApplies is how many summaries the calls of function values applied inside the analyses with function values
	// given (funcspec.go); a work counter that does not depend on the machine.
	SpecValueApplies int `json:"spec_value_applies,omitempty"`
	// ValueCandidatesExamined is how many candidates the calls of function values went over (to make the table of a call
	// site, and then those applied), and CaptureScanElems how many outputs, elements and sinks of summaries were gone
	// over to know whether they use captured values. Work counters that do not depend on the machine: both grow as the
	// program does, not as its square.
	ValueCandidatesExamined int64 `json:"value_candidates_examined"`
	CaptureScanElems        int64 `json:"capture_scan_elems"`
	DurationMilli           int64 `json:"duration_ms"`
	// DepSpentMilli and OwnSpentMilli are the time spent analysing the functions of the dependencies and of the code itself (the sum over all workers).
	// The shape of the call graph: the levels of components, the size of the
	// largest component (functions that call each other, analysed one after the
	// other) and the most components in one level.
	Levels     int `json:"levels,omitempty"`
	LargestSCC int `json:"largest_scc,omitempty"`
	// LargestSCCDeps is the most functions of the dependencies that one component has (what -scc-coarsen is compared with).
	LargestSCCDeps int      `json:"largest_scc_deps,omitempty"`
	WidestLevel    int      `json:"widest_level,omitempty"`
	DepSpentMilli  int64    `json:"dep_spent_ms,omitempty"`
	OwnSpentMilli  int64    `json:"own_spent_ms,omitempty"`
	NotConverged   []string `json:"not_converged,omitempty"`
	TimedOut       bool     `json:"timed_out,omitempty"`
	// MemoryStopped: the run was stopped because the memory of the process neared -stop-memory; the functions not analysed yet are missing
	MemoryStopped bool `json:"memory_stopped,omitempty"`
	// MemoryStoppedStage is the stage of the run at which that was: extract, load (both before the analysis, which did not
	// run), taint, or write (the findings were being written)
	MemoryStoppedStage string `json:"memory_stopped_stage,omitempty"`
	// TestsSkipped is what was not read because the build does not ship it; absent when nothing was left out.
	TestsSkipped *ir.TestsSkipped `json:"tests_skipped,omitempty"`
	// DroppedGlobals are the package variables that a rule says hold nothing, and the number of functions
	// that wrote to them.
	DroppedGlobals []DroppedGlobal `json:"dropped_globals,omitempty"`
	// IdentityGlobalStores is the number of closures given away whose write of a global was left out: it writes back
	// the value read from the same global, whole, which adds nothing.
	IdentityGlobalStores int `json:"identity_global_stores,omitempty"`
	// FlatOutputs counts the elements of the results and of the parameter outputs of the summaries that did not keep the shape of
	// what they read (OutElem.KeepShape), by why (flatcause.go): the application of one puts what it finds into the whole cell
	// of the caller. A diagnostic of -pass-stats: it changes nothing in what is found.
	FlatOutputs map[string]int `json:"flat_outputs,omitempty"`
	// PassChanges and UnmodeledTop are the diagnostics of -pass-stats: what changed in the summaries in each
	// pass, and the functions without a model that tainted values reached the most.
	PassChanges  []PassChange      `json:"pass_changes,omitempty"`
	PassSizes    []PassSize        `json:"pass_sizes,omitempty"`
	UnmodeledTop []UnmodeledSymbol `json:"unmodeled_top,omitempty"`
	// PackagesTop and DispatchCandidates are the same kind: where the work went, by package, and how many
	// functions the dynamic calls may reach.
	PackagesTop []PackageStat `json:"packages_top,omitempty"`
	// SlowestFuncs is the 10 functions with the longest single analysis (-pass-stats; times are a clock).
	SlowestFuncs []SlowFunc `json:"slowest_funcs,omitempty"`
	// LargestSCCPackages is the packages of the functions of the largest component, the 10 with the most (-pass-stats).
	// It is made from the call graph before the analysis starts, so a run that timed out has it too.
	LargestSCCPackages []SCCPackage `json:"largest_scc_packages,omitempty"`
	// SummarySizes is how the elements of the summaries are spread over the functions, and what they are made of (-pass-stats).
	SummarySizes       *SummarySizes       `json:"summary_sizes,omitempty"`
	DispatchCandidates *DispatchCandidates `json:"dispatch_candidates,omitempty"`
	// DispatchNotNarrowed counts the calls through Fn::call (Rust) that have several candidates and kept every
	// one, by why: the callers of a function may not all be read, the receiver comes from something that is not
	// followed, or a limit was reached. Absent when there was none (a run of another language).
	DispatchNotNarrowed *NotNarrowed `json:"dispatch_not_narrowed,omitempty"`
	// Unstable lists (up to ten) functions whose summary still changed in
	// the last pass, when the run did not converge (empty when it converged); UnstableCount is
	// how many there were.
	Unstable      []string `json:"unstable,omitempty"`
	UnstableCount int      `json:"unstable_count,omitempty"`
	// BudgetExhausted, FuncTimeouts and RunTimeouts count the functions whose analysis was
	// stopped by the work limit (Budget: the same on any machine), by the time limit of one
	// function (-func-timeout: a clock) and by the time limit of the run (-timeout: a clock);
	// a function is counted once, under the clock when it was stopped by one.
	BudgetExhausted int `json:"budget_exhausted"`
	FuncTimeouts    int `json:"func_timeouts"`
	RunTimeouts     int `json:"run_timeouts,omitempty"`
	// FuncTimeoutOvershootMilli is the longest time that the analysis of one function ran past -func-timeout before it stopped, and
	// TimeoutOvershootMilli the time that the run ran past -timeout (duration_ms minus the limit): the clock is looked at between the
	// steps of the work, so a stop is never exact, and a limit that is passed by much is said here and not left to be found in duration_ms.
	// Absent when the limit was not reached or was kept.
	FuncTimeoutOvershootMilli int64 `json:"func_timeout_overshoot_ms,omitempty"`
	TimeoutOvershootMilli     int64 `json:"timeout_overshoot_ms,omitempty"`
	// LoadDependent is true when the result depends on the load of the machine: a function was
	// stopped by a clock, or the run was, or the run was stopped by -stop-memory (when the memory is collected differs).
	LoadDependent bool `json:"load_dependent,omitempty"`

	// Sizes of the summaries, to see where the time goes.
	SummaryElems int `json:"summary_elems"`
	// SummarySinkReaches is the number of ways from a parameter to a sink that the summaries hold (SinkReach), over all
	// functions. Neither SummaryElems nor AddsTotal counts them.
	SummarySinkReaches int    `json:"summary_sink_reaches"`
	SummarySteps       int    `json:"summary_steps"`
	LargestSummary     string `json:"largest_summary,omitempty"`
	LargestElems       int    `json:"largest_summary_elems,omitempty"`
	// LargestSinkSummary is the function whose summary holds the most sink reaches, and LargestSinkReaches their number.
	LargestSinkSummary string `json:"largest_sink_summary,omitempty"`
	LargestSinkReaches int    `json:"largest_summary_sink_reaches,omitempty"`
	// SummaryElemBytesEst is a guide to the memory of the summaries: SummaryElems times the size of one element record (OutElem
	// itself; the steps it points to are shared and the guards and names are small, so they are left out: a lower guide, not a measure).
	// CellPathsTotal is the number of (root, path) cells that the function analyses built, summed over all analyses (the re-analyses
	// too), and LargestCellPaths the most in one analysis: the cells are the bulk of the memory while a function is analysed, and are
	// freed after it. A worker may hold several analyses at once (the analysis of a callee with the function values or constants of
	// a call runs while the caller's cells are live), so workers x LargestCellPaths is only a rough order of what is held at once.
	// Counts, the same on any machine.
	SummaryElemBytesEst int64 `json:"summary_elem_bytes_est,omitempty"`
	CellPathsTotal      int64 `json:"cell_paths_total,omitempty"`
	LargestCellPaths    int   `json:"largest_cell_paths,omitempty"`
	// FindingsBuilt is the number of findings the engine assembled (before the findings of a parameter were merged and before
	// -categories filtered), and PathStepsTotal the sum of the steps of the paths the findings keep. They do not depend on the clock or on
	// the order of the workers: recorded by the scale watch to compare a change before and after, never gated.
	FindingsBuilt  int `json:"findings_built"`
	PathStepsTotal int `json:"path_steps_total"`
	// IRBytes is the size of the stream of IR the extractors wrote, ExtractorMilli the time of the extractor processes and ReadMilli
	// the time of the core to decode the stream, without the time it waited for the extractor to write (so it does not
	// grow with a slow extractor; the two can still overlap when the IR goes to disk). Only a run that ran an extractor of
	// Dart or Rust has them; the times are a clock.
	IRBytes        int64 `json:"ir_bytes,omitempty"`
	ExtractorMilli int64 `json:"extractor_ms,omitempty"`
	ReadMilli      int64 `json:"read_ms,omitempty"`
	// Extract says, for each language that was read, the time of the stages of its extraction and what its packages took.
	// A run that read an IR file has none.
	Extract []extractstats.Language `json:"extract,omitempty"`
	// OutWidenedFuncs and OutWidenedOutputs: the functions whose final summary has an output that was widened
	// (more than 24 elements, the parts of a parameter merged into the whole of it), and how many such outputs
	// there are (the out_limit record).
	// SCCCoarsened is the number of components whose dependency functions are solved at depth 0 because the component
	// is large (the scc_coarsened records). A run with the setting off has none.
	SCCCoarsened      int `json:"scc_coarsened,omitempty"`
	OutWidenedFuncs   int `json:"out_widened_funcs,omitempty"`
	OutWidenedOutputs int `json:"out_widened_outputs,omitempty"`
	// The work of the analysis, counted in the elements put into the sets (the same count as Budget): always in the
	// output, 0 too. AddsTotal is the sum over all functions and all their analyses (the re-analyses too);
	// AddsMaxSingleRun is the largest of one analysis (what Budget is compared with); AddsMaxFunctionTotal is the
	// largest sum of one function; AddsPerFunction spreads the functions by that sum. Numbers only, no function name.
	// They do not depend on the order of the workers; a function that a clock stopped has the count up to the stop.
	AddsTotal            int64        `json:"adds_total"`
	AddsMaxSingleRun     int64        `json:"adds_max_single_run"`
	AddsMaxFunctionTotal int64        `json:"adds_max_function_total"`
	AddsPerFunction      []AddsBucket `json:"adds_per_function"`
}

// AddsBucket is one row of Stats.AddsPerFunction: the functions whose total adds are in [From, To) (To 0: no upper
// bound), how many there are, and the sum of their adds.
type AddsBucket struct {
	From      int64 `json:"from"`
	To        int64 `json:"to"`
	Functions int   `json:"functions"`
	Adds      int64 `json:"adds"`
}

// addsBounds are the upper bounds of the rows of AddsPerFunction (the last row has none).
var addsBounds = []int64{1e3, 1e4, 1e5, 1e6}

func (e *Engine) addsStats(st *Stats) {
	rows := make([]AddsBucket, len(addsBounds)+1)
	var lo int64
	for i, b := range addsBounds {
		rows[i].From, rows[i].To = lo, b
		lo = b
	}
	rows[len(addsBounds)].From = lo
	for _, a := range e.addsTotal {
		i := 0
		for i < len(addsBounds) && a >= addsBounds[i] {
			i++
		}
		rows[i].Functions++
		rows[i].Adds += a
		st.AddsTotal += a
		if a > st.AddsMaxFunctionTotal {
			st.AddsMaxFunctionTotal = a
		}
	}
	st.AddsMaxSingleRun = e.addsMaxRun
	st.AddsPerFunction = rows
}

// Result is the outcome of a run.
type Result struct {
	// DependencySinksOverLimit says that the run was given up because there were more ways to sinks inside dependencies
	// than its limit: nothing else of the result is set but DependencySinkReaches.
	DependencySinkReaches    int64          `json:"-"` // the ways to sinks inside dependencies that the summaries held
	DependencySinksOverLimit bool           `json:"-"`
	Findings                 []*Finding     `json:"findings"`
	Uncertainties            []*Uncertainty `json:"uncertainties"`
	// Suppressions are the places where a model removed taint that the output lists: a cut of
	// a result (a pure model, or flows that leave an operand out) by a model of any origin, a built-in one included.
	Suppressions []*Suppression `json:"suppressions,omitempty"`
	// ModelStops is where models of any origin (built-in ones included) removed taint, counted for each model
	// (summary.model_stops). Not in the output of the engine: the report makes it.
	ModelStops []ModelStop `json:"-"`
	// CheckedFlows are the flows that already_checked of a source took away, and AppliedChecks the items of
	// already_checked that were put on a value (unchecked.go). Not in the output of the engine: the report makes it.
	CheckedFlows  []*CheckedFlow           `json:"-"`
	AppliedChecks map[model.Guarantee]bool `json:"-"`
	Stats         Stats                    `json:"stats"`
	// Unfinished are the functions that were still to be analysed when a limit of the whole run stopped it
	// (summary.functions_unfinished). Not in the output of the engine: the report makes it.
	Unfinished []UnfinishedFunc `json:"-"`
	// FuncCosts is what each function cost (Options.FuncCosts). Not in the output of the engine: "models heavy" lists it.
	FuncCosts []FuncCost `json:"-"`
	// Cycles is the large groups of functions that call each other (Options.FuncCosts), listed beside FuncCosts.
	Cycles []Cycle `json:"-"`
	// FindingsNotBuilt is the number of flows that were not made into findings because a limit of the run was reached while
	// the findings were built. Not in the output of the engine: a note of depth_limit says it.
	FindingsNotBuilt int `json:"-"`
	// NumericStops is, for each function where a value that would carry taint was dropped because it is a number or a
	// bool, how many times (summary.numeric_stops). Not in the output of the engine: the report makes it.
	NumericStops []NumericStopCount `json:"-"`
	// ValueCandidates is how many candidates the calls of function values have, in the IR (summary.value_candidates): by
	// the bucket of the number the call was found with. DispatchApplied is how many candidates the analysis applied, over the
	// calls through an interface, a trait or a function value (summary.dispatch_candidates_applied). Not in the output of
	// the engine: the report makes them.
	ValueCandidates map[string]int `json:"-"`
	DispatchApplied int            `json:"-"`
}

// NumericStopCount is the number of times the numeric and bool rule dropped taint in one function.
type NumericStopCount struct {
	Func       string
	Dependency bool
	Char       int // values read as one character of a text (a byte, a rune)
	Other      int // lengths, counters, conversions, comparisons, numbers a model makes
}
