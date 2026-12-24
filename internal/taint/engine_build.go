package taint

import (
	"fmt"
	"sort"
	"time"
)

// lateBuildGrace is how long the findings are built for when a limit of the run had already been reached before the first one:
// what the stopped analysis found is what the run is to report, so the limit cannot end the building at once, and it must not be
// left without an end either.
const lateBuildGrace = 30 * time.Second

// builtFindings is what buildFindings made. left is the number of flows that were not made into findings because a limit of the
// run was reached (memory says it was -stop-memory, else -timeout); flows is the number there were.
type builtFindings struct {
	findings    []*Finding
	flows, left int
	memory      bool
}

// buildFindings makes the findings of the flows, looking at the limits of the run before each one. The order is that of the
// flows' keys, not of the map, so that the same stop leaves the same findings.
func (e *Engine) buildFindings(flows map[findingKey]*rawFinding) builtFindings {
	keys := make([]findingKey, 0, len(flows))
	for k := range flows {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].origin != keys[j].origin {
			return keys[i].origin < keys[j].origin
		}
		return keys[i].sink < keys[j].sink
	})
	b := builtFindings{findings: []*Finding{}, flows: len(keys)}
	memory := func() bool { return e.opts.MemoryStop != nil && e.opts.MemoryStop.Load() }
	clock := func() bool {
		return e.opts.TimeUp != nil && e.opts.TimeUp.Load() || !e.deadline.IsZero() && time.Now().After(e.deadline)
	}
	reached := func() bool { return memory() || clock() }
	if reached() {
		end := time.Now().Add(e.lateGrace)
		reached = func() bool { return time.Now().After(end) }
	}
	for i, k := range keys {
		if reached() {
			b.left, b.memory = len(keys)-i, memory()
			break
		}
		if f := e.buildFinding(flows[k]); f != nil {
			b.findings = append(b.findings, f)
			if e.opts.AfterFinding != nil {
				e.opts.AfterFinding()
			}
		}
	}
	return b
}

// noteNotBuilt marks the result of a run whose findings were not all built: the stats (summary.incomplete) and a note that says
// how many flows are missing.
func (r *Result) noteNotBuilt(b builtFindings) {
	if b.left == 0 {
		return
	}
	limit := "the time limit"
	if b.memory {
		limit = "the memory limit (-stop-memory)"
		r.Stats.MemoryStopped = true
	} else {
		r.Stats.TimedOut = true
	}
	r.Stats.LoadDependent = true
	r.FindingsNotBuilt = b.left
	r.Uncertainties = append(r.Uncertainties, newUncertainty(KindDepthLimit,
		fmt.Sprintf("%s was reached while the findings were built: %d of the %d flows found were not made into findings and are missing from the result", limit, b.left, b.flows), ""))
}
