package taint

import (
	"sync/atomic"
	"time"
)

// The limits are looked at while a function is analysed (analyze, outOfTime) and while its summary is made (summarize, and
// the writes to package variables of compute). A function that either stage stops is degraded: it is said in the result
// and it is not analysed again.

// degClocks are the reasons of a stop that depend on the machine.
const degClocks = degFuncTimeout | degRunTimeout | degMemoryStop

// testClock and atSummary are hooks of the tests, nil in every real run: the time that the limits of a function are compared
// with, and a call made when the summary stage of a function begins.
var (
	testClock atomic.Pointer[func() time.Time]
	atSummary atomic.Pointer[func(fn string)]
)

func now() time.Time {
	if f := testClock.Load(); f != nil {
		return (*f)()
	}
	return time.Now()
}

// stopSignalled says whether the run was told to stop (Options.MemoryStop, Options.TimeUp): the reason it leaves, or 0.
func (e *Engine) stopSignalled() uint8 {
	switch {
	case e.opts.MemoryStop != nil && e.opts.MemoryStop.Load():
		return degMemoryStop
	case e.opts.TimeUp != nil && e.opts.TimeUp.Load():
		return degRunTimeout
	}
	return 0
}

// after looks at the limits now: whether the run was told to stop (timeLimit then says why, and the analysis stays
// stopped) or the time is past limit.
func (s *state) after(limit time.Time) bool {
	if by := s.eng.stopSignalled(); by != 0 {
		s.timeUp, s.timeLimit = true, by
		return true
	}
	return now().After(limit)
}

// startSummary gives the summary stage its limits. It has the time limit of one function for itself, from its start: a
// function that the limit stopped in analyze still says what was found, in a bounded time. The limit and the stop of the
// whole run are the same as in analyze, so after them nothing more is made.
func (s *state) startSummary() {
	if s.limit.IsZero() {
		return
	}
	limit, timeLimit := now().Add(s.funcTimeout()), degFuncTimeout
	if d := s.eng.deadline; !d.IsZero() && d.Before(limit) {
		limit, timeLimit = d, degRunTimeout
	}
	s.limit, s.timeLimit, s.timeUp = limit, timeLimit, false
	if f := atSummary.Load(); f != nil {
		(*f)(s.fn.ID)
	}
	if s.after(limit) {
		s.timeUp = true
	}
}

// summaryStops is asked before each unit of work of the summary stage: true when a limit has passed. The work is then
// left out, so the function is marked as cut.
func (s *state) summaryStops() bool {
	if !s.outOfTime() {
		return false
	}
	s.exceeded = true
	s.exceededBy |= s.timeLimit
	return true
}
