package report

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// IncompleteReasons says why the analysis of st did not finish (nil when it did). A limit of the whole run counts, and so does
// a function that was cut by its own limit (-func-timeout: stats.func_timeouts; the work limit: stats.budget_exhausted)
// even when the run converged (of the last analysis: functions of dependencies that an earlier one had stopped were left out and the code analysed again, Reanalysis): the summary of that function may miss flows, and "no source reaches it" is then not an answer
// that looked everywhere (the section of the cut of a function). They are told apart, and
// the exit code is one. Which functions were cut is in the depth_limit notes (func_timeout:, budget:) of the findings and
// the uncertainties. A new stop of the whole run (the memory limit) is added here.
func IncompleteReasons(st *taint.Stats) []string {
	reasons := []string{}
	if st.TimedOut || st.RunTimeouts > 0 {
		reasons = append(reasons, ReasonTimeout)
	}
	if st.MemoryStopped {
		reasons = append(reasons, ReasonMemory)
	}
	if !st.Converged && !st.TimedOut && !st.MemoryStopped {
		reasons = append(reasons, ReasonNotConverged)
	}
	if st.FuncTimeouts > 0 {
		reasons = append(reasons, ReasonFuncTimeout)
	}
	if st.BudgetExhausted > 0 {
		reasons = append(reasons, ReasonBudget)
	}
	return reasons
}

// IncompleteState says whether the analysis that this report holds finished, and why not. A query of a saved index
// carries it to its output: the index holds no new run, and "nothing reaches the sink" read from an index of a run that
// timed out is "not looked for". The index of the form that has summary.incomplete says it as it was
// written; an older one has it made from its stats; one that has neither is incomplete with the reason "unknown" (not
// "complete": it is not known). The reasons are an array (empty when complete), never null.
func (r *Report) IncompleteState() (bool, []string) {
	if r.Summary.IncompleteReasons != nil {
		return len(r.Summary.IncompleteReasons) > 0 || r.Summary.Incomplete, r.Summary.IncompleteReasons
	}
	if r.Summary.Incomplete {
		return true, []string{ReasonUnknown}
	}
	if reflect.DeepEqual(r.Stats, taint.Stats{}) {
		return true, []string{ReasonUnknown}
	}
	reasons := IncompleteReasons(&r.Stats)
	return len(reasons) > 0, reasons
}

// UnreadReasons are the incomplete_reasons of the units that were not read where that means the project's code is missing
// from the result: "unread_package:<package>:<kind>" for the first ten (the most functions first), "unread_package:<N>-more"
// for the rest. kind is "type_error" (the package does not type-check), "dependency_error" (it imports one that does not),
// "not_read", "cgo" (files that -untrusted did not read; all Go: ir.LoadError.UnreadKind) or "package_config_missing" (a Dart project that `dart pub get` was not run
// in: its imports do not resolve and its rules do not match). The other Dart and Rust unread units are left unread on purpose
// and are not told here.
func UnreadReasons(errs []ir.LoadError) []string {
	type unit struct {
		ir.LoadError
		kind string
	}
	var told []unit
	for _, e := range errs {
		if k := unreadKindOf(e); k != "" {
			told = append(told, unit{e, k})
		}
	}
	sort.SliceStable(told, func(i, j int) bool {
		a, b := told[i], told[j]
		if a.Functions != b.Functions {
			return a.Functions > b.Functions
		}
		return a.Package < b.Package
	})
	var reasons []string
	for i, e := range told {
		if i == 10 {
			reasons = append(reasons, fmt.Sprintf("%s:%d-more", ReasonUnreadPackage, len(told)-10))
			break
		}
		reasons = append(reasons, fmt.Sprintf("%s:%s:%s", ReasonUnreadPackage, e.Package, e.kind))
	}
	return reasons
}

// unreadKindOf is the kind of the reason that e makes, or "" when e does not make the run incomplete.
func unreadKindOf(e ir.LoadError) string {
	if !e.Unread {
		return ""
	}
	if e.UnreadKind != "" {
		return e.UnreadKind
	}
	if strings.HasPrefix(e.Message, ir.PackageConfigMissingPrefix) {
		return KindPackageConfigMissing
	}
	return ""
}

// KindPackageConfigMissing is the kind of the unread_package reason of a Dart project with no .dart_tool/package_config.json.
const KindPackageConfigMissing = "package_config_missing"

// MarkMemoryStopped says of the report of an earlier analysis of a run that -stop-memory stopped a later one, at stage,
// before it could analyse: the run is incomplete and depends on the load of the machine; the findings stand.
func (r *Report) MarkMemoryStopped(stage string) {
	r.Stats.MemoryStopped, r.Stats.MemoryStoppedStage, r.Stats.LoadDependent = true, stage, true
	r.Summary.LoadDependent, r.Summary.LoadDependentNote = true, loadDependentNote(&r.Stats)
	r.Summary.Incomplete = true
	r.Summary.IncompleteReasons = append([]string{ReasonMemory}, r.Summary.IncompleteReasons...)
}
