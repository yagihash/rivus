package main

import (
	"io"
	"time"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/runlimit"
)

// The writing of the findings, into the graph file and into the JSON, takes time that grows with their number, so it
// looks at the limits of the run before each one, as the building of them does.

// writeGrace is the grace of a writing that begins now.
func (o *analyzeOpts) writeGrace() time.Duration {
	if !o.memStop.fired() {
		return runlimit.Grace
	}
	return o.memoryGrace()
}

// memoryGrace is the grace that the line of -stop-memory leaves a writing.
func (o *analyzeOpts) memoryGrace() time.Duration {
	if o.memWriteGrace != 0 {
		return o.memWriteGrace
	}
	return runlimit.MemoryGrace
}

// writeGate is the gate of one writing of the findings; nil when the run has no limit. done ends what it started. within
// is how long after the line of -stop-memory this writing may still go on (runlimit.StoreWithin, ReportWithin). A test
// makes the limit be reached after after findings (0: none).
func (o *analyzeOpts) writeGate(after int, within time.Duration) (gate runlimit.Check, done func()) {
	done = func() {}
	stop, deadline := o.memStop, o.deadline
	if stop == nil && deadline.IsZero() {
		return nil, done
	}
	if stop != nil && !stop.fired() {
		// the monitor of the analysis has ended or is between two phases: this one samples while the findings are written
		mon := startMemMonitor(stop)
		done = func() { mon.stop() }
	}
	// after the monitor's first sample: the line that it finds there was reached before the writing
	grace := o.writeGrace()
	testUp, asked := false, 0
	look := runlimit.Gate(stop.fired, func() bool { return testUp || !deadline.IsZero() && time.Now().After(deadline) }, grace, o.memoryGrace(), func() time.Time {
		if at := stop.reachedAt(); !at.IsZero() {
			return at.Add(within)
		}
		return time.Time{}
	})
	return func() (bool, bool) {
		if after > 0 {
			if asked++; asked == after+1 {
				if stop != nil {
					stop.check(stop.Bytes)
				} else {
					testUp = true
				}
			}
		}
		return look()
	}, done
}

// writeResult writes the result of an analysis (a report or the answer to a query) to w. A limit of the run that is
// reached while its findings are written leaves the rest out, which v then says.
func (o *analyzeOpts) writeResult(w io.Writer, v any) error {
	gate, done := o.writeGate(o.limits.stopAfterWritten, runlimit.ReportWithin)
	defer done()
	return report.WriteJSONUntil(w, v, gate, stageWrite)
}
