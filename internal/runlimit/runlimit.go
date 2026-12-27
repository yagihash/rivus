// Package runlimit is how a step that comes after the analysis looks at the limits of the run (-timeout,
// -stop-memory): the building of the findings, and the writing of them to the graph file and to the report. Such a step
// calls its gate before each item, and what the gate stops is told in the result.
package runlimit

import "time"

// Grace is how long a step goes on when a limit of the run had already been reached before its first item: what the
// stopped run found is what the run is to report, so the limit cannot end the step at once, and it must not be left
// without an end either.
const Grace = 30 * time.Second

// MemoryGrace is the grace of a writing of the findings that begins after -stop-memory was reached, and what is left at
// most to a step that is in its grace for the clock when the line of -stop-memory is reached. It is shorter than Grace:
// the last guard ends a run one minute after the line, and the findings are built (30 s at most), written into the graph
// file and written into the report within it.
const MemoryGrace = 10 * time.Second

// The graces alone start afresh at each step, and the steps after the line add up to most of the minute of the last
// guard, which ends the run with no result: what comes between them (the stopping of the analysis, the writing of the
// graph, the lists of the report that no gate cuts) would take the rest. So each step also has a latest end counted from
// the line itself, and the one that comes later than planned leaves findings out instead of the result being lost. The
// report is written last, so its end is the latest. A part that looks at no limit and takes more than the minute by
// itself is not helped by these: the run still ends with no result.
const (
	BuildWithin  = 30 * time.Second // the building of the findings
	StoreWithin  = 40 * time.Second // their writing into the graph file
	ReportWithin = 50 * time.Second // their writing into the report
)

// Check is asked before each item of a step: whether to stop there, and whether it is the memory limit that says so.
type Check func() (stop, byMemory bool)

// Gate is the look at the limits of one step: it says whether the step is to stop before its next item, and whether
// -stop-memory is why (else it is the clock). memory and clock say whether each limit has been reached; they are
// looked at when the gate is made and then at each call. A limit reached while the step goes on stops it at once; one
// that was reached before it lets it go on for grace. When only the clock was reached before it, the line of
// -stop-memory reached during that grace leaves memoryGrace at most. by (nil: none) is the latest end of the step that
// the line of -stop-memory sets, asked once the line was reached (zero: none); it only ever shortens a grace.
func Gate(memory, clock func() bool, grace, memoryGrace time.Duration, by func() time.Time) Check {
	reached := func() bool { return memory() || clock() }
	if byMemory := memory(); byMemory || clock() {
		end := time.Now().Add(grace)
		within := func() {
			if by == nil {
				return
			}
			if last := by(); !last.IsZero() && last.Before(end) {
				end = last
			}
		}
		if byMemory {
			within()
		}
		reached = func() bool {
			if !byMemory && memory() {
				byMemory = true
				if short := time.Now().Add(memoryGrace); short.Before(end) {
					end = short
				}
				within()
			}
			return time.Now().After(end)
		}
	}
	return func() (bool, bool) {
		if !reached() {
			return false, false
		}
		return true, memory()
	}
}
