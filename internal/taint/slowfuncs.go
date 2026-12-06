package taint

import (
	"sort"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// SlowFunc is one function of Stats.SlowestFuncs (-pass-stats): the longest time one analysis of it took
// (MaxMilli, what -func-timeout is compared with), the time of all its analyses (TotalMilli, what four times
// -func-timeout is compared with), how many analyses there were, and the adds of the one that took the longest.
// The times are a clock: they differ from run to run and from machine to machine. Adds is the same on any machine.
type SlowFunc struct {
	Func       string `json:"func"`
	Dep        bool   `json:"dep,omitempty"`
	MaxMilli   int64  `json:"max_ms"`
	TotalMilli int64  `json:"total_ms"`
	Analyses   int    `json:"analyses"`
	Adds       int64  `json:"adds"`
}

type slowAcc struct {
	max, total time.Duration
	n          int
	adds       int64
}

// noteFuncTime records one analysis of a function. It is called with e.mu held, and only with -pass-stats.
func (e *Engine) noteFuncTime(fn *sg.Func, took time.Duration, adds int64) {
	if !e.opts.PassStats {
		return
	}
	if e.slow == nil {
		e.slow = map[*sg.Func]*slowAcc{}
	}
	a := e.slow[fn]
	if a == nil {
		a = &slowAcc{}
		e.slow[fn] = a
	}
	a.n++
	a.total += took
	if took > a.max {
		a.max, a.adds = took, adds
	}
}

// slowestFuncs is the 10 functions with the longest single analysis (ties: the name).
func (e *Engine) slowestFuncs() []SlowFunc {
	out := make([]SlowFunc, 0, len(e.slow))
	for fn, a := range e.slow {
		out = append(out, SlowFunc{Func: fn.ID, Dep: fn.Dep, MaxMilli: a.max.Milliseconds(), TotalMilli: a.total.Milliseconds(), Analyses: a.n, Adds: a.adds})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].MaxMilli != out[j].MaxMilli {
			return out[i].MaxMilli > out[j].MaxMilli
		}
		return out[i].Func < out[j].Func
	})
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}
