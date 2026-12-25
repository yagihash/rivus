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

// Check is asked before each item of a step: whether to stop there, and whether it is the memory limit that says so.
type Check func() (stop, byMemory bool)

// Gate is the look at the limits of one step: it says whether the step is to stop before its next item, and whether
// -stop-memory is why (else it is the clock). memory and clock say whether each limit has been reached; they are
// looked at when the gate is made and then at each call. A limit reached while the step goes on stops it at once; one
// that was reached before it lets it go on for grace. When only the clock was reached before it, the line of
// -stop-memory reached during that grace leaves memoryGrace at most.
func Gate(memory, clock func() bool, grace, memoryGrace time.Duration) Check {
	reached := func() bool { return memory() || clock() }
	if byMemory := memory(); byMemory || clock() {
		end := time.Now().Add(grace)
		reached = func() bool {
			if !byMemory && memory() {
				byMemory = true
				if short := time.Now().Add(memoryGrace); short.Before(end) {
					end = short
				}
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
