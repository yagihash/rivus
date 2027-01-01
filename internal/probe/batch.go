package probe

import (
	"runtime"
	"runtime/debug"
	"slices"
	"sync/atomic"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// The targets of a package are not analysed in one run: a run that a limit stops leaves out what it had not reached, so
// one target that reaches a heavy function would take with it those that need a few functions. They are analysed in
// batches, those that reach the fewest functions first, each on the part of the graph that its targets reach.

// batch is one run of the engine.
type batch struct {
	targets []target
	reach   map[*sg.Func]bool
}

// batchGrowth bounds a batch: it grows to at most 1/batchGrowth more than what its first target reaches. The width is a
// share and not a number, as what the initializers alone reach differs a hundredfold between packages.
const batchGrowth = 4

// batchesOf orders the targets by the number of functions that each reaches and groups the neighbours in that order that
// reach about the same part. With whole, there is one batch of the whole graph.
func batchesOf(graph *sg.Program, targets []target, whole bool) []batch {
	if whole {
		all := map[*sg.Func]bool{}
		for _, fn := range graph.Funcs {
			all[fn] = true
		}
		return []batch{{targets, all}}
	}
	each := make([]batch, len(targets))
	for i, t := range targets {
		var roots []*sg.Func
		for _, s := range rootsOfTarget(t) {
			roots = append(roots, graph.ByID[s])
		}
		each[i] = batch{[]target{t}, graph.Reach(roots...)}
	}
	slices.SortStableFunc(each, func(a, b batch) int { return len(a.reach) - len(b.reach) })
	var out []batch
	var most int
	for _, one := range each {
		if n := len(out) - 1; n >= 0 {
			more := 0
			for fn := range one.reach {
				if !out[n].reach[fn] {
					more++
				}
			}
			if len(out[n].reach)+more <= most {
				out[n].targets = append(out[n].targets, one.targets...)
				for fn := range one.reach {
					out[n].reach[fn] = true
				}
				continue
			}
		}
		most = len(one.reach) + len(one.reach)/batchGrowth
		out = append(out, one)
	}
	return out
}

// bounds are where the analysis of the batches stops: the zero value is nowhere.
type bounds struct {
	deadline time.Time
	// memory is the number of bytes that the process may hold.
	memory uint64
}

// memoryStop sets the flag that stops a run of the engine (taint.Options.MemoryStop) when the process holds too much.
type memoryStop struct {
	limit uint64
	held  func() uint64
	free  func()
	flag  atomic.Bool
}

func newMemoryStop(limit uint64) *memoryStop {
	return &memoryStop{limit: limit, held: heldMemory, free: debug.FreeOSMemory}
}

func heldMemory() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys - m.HeapReleased
}

// watch sets the flag for one run, until the function it returns is called. What the run before left is given back to the
// system first: held memory that is only garbage would stop this run as it starts.
func (s *memoryStop) watch() (end func()) {
	if s.limit == 0 {
		return func() {}
	}
	s.free()
	s.flag.Store(s.held() > s.limit)
	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		for {
			select {
			case <-done:
				return
			case <-time.After(100 * time.Millisecond):
				if s.held() > s.limit {
					s.flag.Store(true)
				}
			}
		}
	}()
	return func() { close(done); <-ended }
}
