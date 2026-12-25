package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/yagihash/rivus/internal/lastguard"
)

// -stop-memory: a limit that stops the run, unlike -max-memory (the soft limit of the Go runtime, which only makes the collector work
// harder and never stops anything). When the memory in use of the process comes within stopMemoryShare of it, the run stops: the
// reason (summary.incomplete_reasons "memory", stats.memory_stopped and the stage in stats.memory_stopped_stage) is written, and
// the exit code is 4. The analysis stops between the analyses of functions, as it does at -timeout: the findings so far and the
// functions that were not analysed (depth_limit) are written. Before the analysis (memstage.go) there are no findings: a part of
// the IR is not analysed.
//
// The findings are built after the analysis (internal/taint/engine_build.go): the flag is looked at before each one, and what
// was not built is told in a note. A run whose analysis the limit had already stopped builds them for a fixed time more,
// and no step goes on past its own time after the line (internal/runlimit).
// Their writing, into the graph file and into the JSON, looks at it in the same way (latewrite.go, internal/runlimit).
//
// The check is the memory monitor's sample (runtime/metrics, no stop of the world; a few microseconds) every memSampleEvery and at the end of
// each phase, and the engine looks at the flag of it before each function. So the run can go on for one sample, or for the function in
// hand, after the limit (before the analysis: stopGrace, memwait.go; in a batch, the step in hand): leave room below the real
// limit (the machine's, the cgroup's). The memory of the extractors (programs of
// their own) is not counted.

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
	// lineAt is when the flag was set (nil: not set)
	lineAt atomic.Pointer[time.Time]
	// stage is the stage the run is at, and firedAt the one it was at when the flag was set (strings)
	stage, firedAt atomic.Value
	// ctx is cancelled when the flag is set
	ctx    context.Context
	cancel context.CancelFunc
}

func (s *memoryStop) firedStage() string {
	v, _ := s.firedAt.Load().(string)
	return v
}

// reachedAt is when the line was reached; zero when it was not, or with no -stop-memory.
func (s *memoryStop) reachedAt() time.Time {
	if s == nil {
		return time.Time{}
	}
	if t := s.lineAt.Load(); t != nil {
		return *t
	}
	return time.Time{}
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
		now := time.Now()
		s.lineAt.CompareAndSwap(nil, &now)
		if v := s.stage.Load(); v != nil {
			s.firedAt.Store(v)
		}
		s.Flag.Store(true)
		lastguard.MemoryLimitReached()
		if s.cancel != nil {
			s.cancel()
		}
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

// say tells on the standard error that the run was stopped. stands says that an analysis before the one that was stopped
// has a result, which is then the result of the run (reanalyze).
func (s *memoryStop) say(stands bool) {
	if s == nil || !s.Flag.Load() {
		return
	}
	stage := s.firedStage()
	what := "the findings so far are written, and what was not finished is told in summary.functions_unfinished and the depth_limit notes"
	switch {
	case stage == stageTaint:
	case stands:
		what = "this analysis did not run, and the result of the one before it stands"
	default:
		what = "the analysis did not run, so there are no findings"
	}
	fmt.Fprintf(os.Stderr, "rivus: stopped by -stop-memory: the memory in use was %d MiB, at the line of %d MiB (95%% of %d MiB), at the %s stage; %s (exit code %d)\n", s.at.Load()>>20, int64(float64(s.Bytes)*stopMemoryShare)>>20, s.Bytes>>20, stage, what, exitIncomplete)
}
