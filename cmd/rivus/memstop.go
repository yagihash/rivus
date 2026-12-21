package main

import (
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
)

// -stop-memory: a limit that stops the run, unlike -max-memory (the soft limit of the Go runtime, which only makes the collector work
// harder and never stops anything). When the memory in use of the process comes within stopMemoryShare of it, the analysis stops
// between the analyses of functions, as it does at -timeout: the findings so far, the functions that were not analysed (depth_limit) and the
// reason (summary.incomplete_reasons "memory", stats.memory_stopped) are written, and the exit code is 4. A run that nears the limit
// while it reads or builds the graph stops at the start of the taint phase, with no findings; the phases before it are not cut.
//
// The check is the memory monitor's sample (runtime/metrics, no stop of the world; a few microseconds) every memSampleEvery and at the end of
// each phase, and the engine looks at the flag of it before each function. So the run can go on for one sample, or for the function in
// hand, after the limit: leave room below the real limit (the machine's, the cgroup's).
const stopMemoryShare = 0.95

// softShare is the share of -stop-memory that the soft limit of the runtime is set to when no other one is given, so that garbage that is
// not collected yet does not count as the memory of the run: the memory in use stays below the line of the stop unless what the analysis holds
// live is close to it.
const softShare = 0.8

// memoryStop is the decision of -stop-memory for one run: the limit, the flag the engine reads, and what was seen when it fired.
type memoryStop struct {
	Bytes int64
	Flag  atomic.Bool
	// at is the memory in use that was read when the flag was set (0: not set)
	at atomic.Int64
}

// parseStopMemory reads the value of -stop-memory: "" and "off" are no limit (0).
func parseStopMemory(v string) (int64, error) {
	if v == "" {
		return 0, nil
	}
	n, off, err := parseMemorySize(v)
	if err != nil {
		return 0, err
	}
	if off {
		return 0, nil
	}
	return n, nil
}

// check sets the flag when inUse is at the line. It never clears it.
func (s *memoryStop) check(inUse int64) {
	if s == nil || s.Bytes <= 0 || s.Flag.Load() {
		return
	}
	if float64(inUse) >= float64(s.Bytes)*stopMemoryShare {
		s.at.Store(inUse)
		s.Flag.Store(true)
	}
}

// softLimitFor is the -max-memory value that a -stop-memory run gets when it was not given one (and GOMEMLIMIT is not set): "" means leave the
// default.
func softLimitFor(stop int64, maxMemory, gomemlimit string) string {
	if stop <= 0 || maxMemory != "" || gomemlimit != "" {
		return maxMemory
	}
	return strconv.FormatInt(int64(float64(stop)*softShare), 10)
}

// say tells on the standard error that the run was stopped.
func (s *memoryStop) say() {
	if s == nil || !s.Flag.Load() {
		return
	}
	fmt.Fprintf(os.Stderr, "rivus: stopped by -stop-memory: the memory in use was %d MiB, at the line of %d MiB (95%% of %d MiB); the findings so far are written and the functions not analysed are in the depth_limit notes (exit code %d)\n", s.at.Load()>>20, int64(float64(s.Bytes)*stopMemoryShare)>>20, s.Bytes>>20, exitIncomplete)
}
