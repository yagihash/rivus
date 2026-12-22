package main

import (
	"context"
	"math"
	"os"
	"runtime/debug"
	"time"

	"github.com/yagihash/rivus/internal/ir"
)

// The stages before the analysis have steps that do not look at -stop-memory for minutes (the Go loader and the call
// graph of x/tools among them). So they run beside the run, which ends at the limit without waiting for them; what is left
// of them goes with the process.

// stopGrace is how long the work has, once the limit is reached, to end by itself: the programs it runs are killed then,
// and it removes their directories. It is short, as the work goes on using memory.
const stopGrace = 2 * time.Second

// stallStageEnv names a stage at whose start the work stops moving for good and does not look at the limit, as a step
// that takes very long does (tests; no flag). It does nothing without -stop-memory.
const stallStageEnv = "RIVUS_INTERNAL_STALL_AT"

func (s *memoryStop) stall(stage string) {
	if s != nil && os.Getenv(stallStageEnv) == stage {
		select {}
	}
}

// await runs work and returns its error. When the limit is reached and work has not ended stopGrace later, it panics as
// checkpoint does, and work is left running: nothing may read what work writes after that. A panic of work that the
// caller recovers from (stopNow, ir.ReadError) is raised again here; another one ends the process where it happened.
func (s *memoryStop) await(work func() error) error {
	type end struct {
		err      error
		panicked any
	}
	done := make(chan end, 1)
	go func() {
		var e end
		defer func() {
			if r := recover(); r != nil {
				switch r.(type) {
				case stopNow, *ir.ReadError:
					e.panicked = r
				default:
					panic(r)
				}
			}
			done <- e
		}()
		e.err = work()
	}()
	var e end
	select {
	case e = <-done:
	case <-s.context().Done():
		select {
		case e = <-done:
		case <-time.After(stopGrace):
			panic(stopNow{s})
		}
	}
	if e.panicked != nil {
		panic(e.panicked)
	}
	return e.err
}

// releaseSoftLimit takes the soft limit of the runtime off once the limit of -stop-memory is reached: what is left is to
// write the result, and with the memory above the soft limit the collector would run all the time meanwhile. The function
// that is returned ends the watch.
func (s *memoryStop) releaseSoftLimit() func() {
	stop := context.AfterFunc(s.context(), func() {
		if s.fired() {
			debug.SetMemoryLimit(math.MaxInt64)
		}
	})
	return func() { stop() }
}
