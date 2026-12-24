package main

import (
	"io"
	"time"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/runlimit"
)

// The writing of the findings, into the graph file and into the JSON, takes time that grows with their number, so it
// looks at the limits of the run before each one, as the building of them does.

// writeMemoryGrace is the grace of a writing that begins after -stop-memory was reached. It is shorter than
// runlimit.Grace: the last guard ends a run one minute after the line, and the findings are built (30 s at most),
// written into the graph file and written into the JSON within it.
const writeMemoryGrace = 10 * time.Second

// writeGate is the gate of one writing of the findings; nil when the run has no limit. done ends what it started. A test
// makes the limit be reached after after findings (0: none).
func (o *analyzeOpts) writeGate(after int) (gate runlimit.Check, done func()) {
	done = func() {}
	stop, deadline := o.memStop, o.deadline
	if stop == nil && deadline.IsZero() {
		return nil, done
	}
	grace := runlimit.Grace
	if stop.fired() {
		grace = writeMemoryGrace
	} else if stop != nil {
		// the monitor of the analysis has ended or is between two phases: this one samples while the findings are written
		mon := startMemMonitor(stop)
		done = func() { mon.stop() }
	}
	testUp, asked := false, 0
	look := runlimit.Gate(stop.fired, func() bool { return testUp || !deadline.IsZero() && time.Now().After(deadline) }, grace)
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
	gate, done := o.writeGate(o.limits.stopAfterWritten)
	defer done()
	return report.WriteJSONUntil(w, v, gate, stageWrite)
}
