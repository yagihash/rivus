package report

import (
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/taint"
)

// A limit of the run (-timeout, -stop-memory) can be reached while the findings are written, to the graph file or to the
// JSON. What is written then holds a part of them, and the report says so as it does of an analysis that did not finish.
// Only findings are left out: the other lists are written whole.

// Cut is a list of findings that a limit of the run ended.
type Cut struct {
	// Dest names what was written: "the report", "the graph file".
	Dest string
	// Written findings of Total are in it.
	Written, Total int
	// ByMemory says that -stop-memory is the limit (else -timeout), and Stage is the stage of the run that was going on.
	ByMemory bool
	Stage    string
}

func (c Cut) reason() string {
	if c.ByMemory {
		return ReasonMemory
	}
	return ReasonTimeout
}

// Note is the sentence that says of the cut.
func (c Cut) Note() string {
	limit := "the time limit (-timeout)"
	if c.ByMemory {
		limit = "the memory limit (-stop-memory)"
	}
	return fmt.Sprintf("%d of %d findings were not written into %s: %s was reached while they were written", c.Total-c.Written, c.Total, c.Dest, limit)
}

// MarkCut says in r that c left findings out: the run is incomplete and depends on the load of the machine, and a
// depth_limit uncertainty of the list says how many. The counts of the findings in summary stay those of what was found.
func (r *Report) MarkCut(c Cut) {
	if !c.ByMemory {
		r.Stats.TimedOut = true
	} else if !r.Stats.MemoryStopped {
		r.Stats.MemoryStopped, r.Stats.MemoryStoppedStage = true, c.Stage
	}
	r.Stats.LoadDependent = true
	r.Summary.LoadDependent, r.Summary.LoadDependentNote = true, loadDependentNote(&r.Stats)
	r.Summary.Incomplete = true
	r.Summary.IncompleteReasons = withReason(r.Summary.IncompleteReasons, c.reason())
	u := taint.NewUncertainty(taint.KindDepthLimit, c.Note(), "")
	r.Uncertainties = append(r.Uncertainties, u)
	p := &r.Summary.Program
	p.Total++
	p.ByKind[u.Kind]++
	p.ByAttribution[u.AttributableTo]++
	r.Summary.setShares()
}

// MarkCut says in the answer that c left findings of it out. The groups still count every finding of the answer.
func (q *QueryResult) MarkCut(c Cut) {
	if !c.ByMemory {
		q.Stats.TimedOut = true
	} else if !q.Stats.MemoryStopped {
		q.Stats.MemoryStopped, q.Stats.MemoryStoppedStage = true, c.Stage
	}
	q.Stats.LoadDependent = true
	q.Incomplete = true
	q.IncompleteReasons = withReason(q.IncompleteReasons, c.reason())
	q.Notes = append(q.Notes, c.Note())
}

// withReason is reasons with reason in front when it is not one of them. reasons is not changed: a copy of the report
// that shares it keeps what it has.
func withReason(reasons []string, reason string) []string {
	if slices.Contains(reasons, reason) {
		return reasons
	}
	return append([]string{reason}, reasons...)
}
