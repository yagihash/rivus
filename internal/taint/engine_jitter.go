package taint

import (
	"sync/atomic"

	"github.com/yagihash/rivus/internal/sg"
)

// dispatchJitter is a hook of the tests: when set, it is called before each unit of work that runParallel hands to a
// worker, so that a test can make the order in which the components of a level (and the functions of a round of a large
// component) start and finish differ from run to run, as a loaded machine does. It is nil in every real run and changes
// nothing in the result of one.
var dispatchJitter atomic.Pointer[func(i int)]

func jitter(i int) {
	if f := dispatchJitter.Load(); f != nil {
		(*f)(i)
	}
}

// noteClockSkip records that a second analysis of fn (the one with the function values it was given, funcspec.go; the one with
// its returned objects seeded, resultseed.go) was stopped by a clock and its result was left out for the one without it. The
// work limit is the same on any machine and is not recorded; a clock is, for the stats count it (func_timeouts,
// run_timeouts, load_dependent) as a stop of fn, as the stop of the first analysis is.
func (e *Engine) noteClockSkip(fn *sg.Func, by uint8) {
	by &= degClocks
	if by == 0 {
		return
	}
	if by&degMemoryStop != 0 {
		e.memoryCut.Store(true)
	}
	e.specMu.Lock()
	defer e.specMu.Unlock()
	if e.clockSkips == nil {
		e.clockSkips = map[*sg.Func]uint8{}
	}
	e.clockSkips[fn] |= by
}
