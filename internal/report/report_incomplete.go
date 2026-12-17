package report

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/yagihash/rivus/internal/taint"
)

// IncompleteReasons says why the analysis of st did not finish (nil when it did). A limit of the whole run counts, and so does
// a function that was cut by its own limit (-func-timeout: stats.func_timeouts; the work limit: stats.budget_exhausted)
// even when the run converged: the summary of that function may miss flows, and "no source reaches it" is then not an answer
// that looked everywhere (the section of the cut of a function). They are told apart, and
// the exit code is one. Which functions were cut is in the depth_limit notes (func_timeout:, budget:) of the findings and
// the uncertainties. A new stop of the whole run (the memory limit) is added here.
func IncompleteReasons(st *taint.Stats) []string {
	reasons := []string{}
	if st.TimedOut || st.RunTimeouts > 0 {
		reasons = append(reasons, ReasonTimeout)
	}
	if !st.Converged && !st.TimedOut {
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

// UnreadReasons are the incomplete_reasons of the packages (units) that were read and not built: what they hold is not in
// the analysis, so "no flow" is not an answer that looked there. One reason for each of the first listed (the most functions
// first), "unread_package:N-more" for the rest; the kind is "type_error" (the unit does not type-check),
// "dependency_error" (it imports one that does not) or "not_read" (any other way of not being read).
func UnreadReasons(u *Unread) []string {
	if u == nil {
		return nil
	}
	reasons := make([]string, 0, len(u.Top)+1)
	for _, p := range u.Top {
		reasons = append(reasons, fmt.Sprintf("%s:%s:%s", ReasonUnreadPackage, p.Package, unreadKind(p.Why)))
	}
	if more := u.Packages - len(u.Top); more > 0 {
		reasons = append(reasons, fmt.Sprintf("%s:%d-more", ReasonUnreadPackage, more))
	}
	return reasons
}

func unreadKind(why string) string {
	switch {
	case strings.Contains(why, "depends on"):
		return "dependency_error"
	case strings.Contains(why, "does not type-check"):
		return "type_error"
	}
	return "not_read"
}
