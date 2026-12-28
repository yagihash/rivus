package main

import (
	"context"
	"math"
	"os"
	"runtime/debug"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/valuecalls"
)

// The stages before the analysis have steps that do not look at -stop-memory for minutes (the Go loader and the call
// graph of x/tools among them). So they run beside the run, which ends at the limit without waiting for them; what is left
// of them goes with the process.

// aside and the other steps here and readGo are functions, not methods of common: common is embedded in other types, so a
// method of it is a method of each of them, and each has a summary of its own in the analysis of rivus by itself, which
// has a clock.

// aside runs a step of those stages. With -stop-memory it is run so that the run can end at the limit while it is still
// going on. A batch waits for the step: the process goes on to the next job, which must not run beside what is left of
// this one (the jobs share the loaded packages, and the memory). What a step writes is not read when the run ends without
// it, so it writes nothing of the options.
func aside(c *common, step func() error) error {
	if c.memStop == nil || c.session != nil {
		return step()
	}
	return c.memStop.await(step)
}

// stopGrace is how long the work has, once the limit is reached, to end by itself: the programs it runs are killed then,
// and it removes their directories. It is short, as the work goes on using memory.
const stopGrace = 2 * time.Second

// stallStageEnv names a stage in one of whose steps the work stops moving for good and does not look at the limit, as a
// step that takes very long does; the limit counts as reached there (tests; no flag). It does nothing without
// -stop-memory.
const stallStageEnv = "RIVUS_INTERNAL_STALL_AT"

func (s *memoryStop) stall(stage string) {
	if s != nil && os.Getenv(stallStageEnv) == stage {
		s.check(s.Bytes)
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
// that is returned ends the watch (once): a release that has begun is over when it returns, so it does not take off a soft
// limit that is set after it (the next job of a batch).
func (s *memoryStop) releaseSoftLimit() func() {
	done := make(chan struct{})
	stop := context.AfterFunc(s.context(), func() {
		defer close(done)
		if s.fired() {
			debug.SetMemoryLimit(math.MaxInt64)
		}
	})
	return func() {
		if !stop() {
			<-done
		}
	}
}

func resolveAside(c *common, src ir.Source) {
	_ = aside(c, func() error { c.memStop.stall(stageLoad); valuecalls.Resolve(src); return nil })
}

func enumerateDepSinksAside(c *common, src ir.Source, texts ir.Texts, rules *model.Rules) (st *sites.Result) {
	_ = aside(c, func() error { st = sites.EnumerateDependencySinks(src, texts, rules); return nil })
	return st
}

func enumerateAside(c *common, src ir.Source, texts ir.Texts, rules *model.Rules) (st *sites.Result) {
	_ = aside(c, func() error { st = sites.Enumerate(src, texts, rules); return nil })
	return st
}
