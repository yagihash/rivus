package report

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// The summary says that a result depends on the load of the machine when a clock stopped the
// analysis, and says nothing when only the work limit did.
func TestSummarySaysWhenTheResultDependsOnTheLoad(t *testing.T) {
	r := &Report{Stats: taint.Stats{BudgetExhausted: 3}}
	if s := summarize(r); s.LoadDependent || s.LoadDependentNote != "" {
		t.Errorf("the work limit alone: %+v", s)
	}
	r = &Report{Stats: taint.Stats{FuncTimeouts: 2, BudgetExhausted: 1, LoadDependent: true}}
	s := summarize(r)
	if !s.LoadDependent || !strings.Contains(s.LoadDependentNote, "depends on the load of the machine") || !strings.Contains(s.LoadDependentNote, "2 function(s)") {
		t.Errorf("a clock: %+v", s)
	}
}

// A stop by memory makes the result depend on the load too, and the note says so, also for a report that is marked after it
// was built (an earlier analysis of a run that stands).
func TestSummarySaysWhenMemoryStoppedTheRun(t *testing.T) {
	r := &Report{Stats: taint.Stats{MemoryStopped: true, LoadDependent: true}}
	if s := summarize(r); !s.LoadDependent || !strings.Contains(s.LoadDependentNote, "-stop-memory") || strings.Contains(s.LoadDependentNote, "function(s)") {
		t.Errorf("memory: %+v", s)
	}
	r = &Report{Summary: Summary{Incomplete: true, IncompleteReasons: []string{"timeout"}}, Stats: taint.Stats{TimedOut: true, LoadDependent: true}}
	r.MarkMemoryStopped("load")
	if r.Stats.MemoryStoppedStage != "load" || strings.Join(r.Summary.IncompleteReasons, ",") != "memory,timeout" ||
		!strings.Contains(r.Summary.LoadDependentNote, "-stop-memory") || !strings.Contains(r.Summary.LoadDependentNote, "-timeout") {
		t.Errorf("marked: %+v %+v", r.Summary, r.Stats)
	}
}
