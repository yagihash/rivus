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
// batches, those that reach the least code first, each on the part of the graph that its targets reach.

// batch is one run of the engine.
type batch struct {
	targets []target
	reach   map[*sg.Func]bool
}

// The width of a batch is counted in instructions beyond the base, which is what the initializers of the packages of the
// targets reach: every batch solves the base again, so what a target adds to it is what tells it from another. Sizes are
// of instructions and not of functions, as one initializer can hold tables of tens of thousands of them. A batch grows to
// twice what its first target adds, or to 1/baseShare of the base: less than that beside the base is not worth solving
// the base once more. Both are shares, as what the bases hold differs a hundredfold between packages.
const baseShare = 16

// batchesOf orders the targets by what each adds to the base and groups the neighbours in that order that add about the
// same. With whole, there is one batch of the whole graph.
func batchesOf(graph *sg.Program, targets []target, whole bool) []batch {
	if whole {
		all := map[*sg.Func]bool{}
		for _, fn := range graph.Funcs {
			all[fn] = true
		}
		return []batch{{targets, all}}
	}
	var inits []*sg.Func
	for _, t := range targets {
		for _, s := range rootsOfTarget(t)[1:] {
			inits = append(inits, graph.ByID[s])
		}
	}
	base := graph.Reach(inits...)
	// beyond is the size of the functions of reach that are neither of the base nor in have.
	beyond := func(reach, have map[*sg.Func]bool) (n int) {
		for fn := range reach {
			if !base[fn] && !have[fn] {
				n += instructions(fn)
			}
		}
		return n
	}
	type sized struct {
		batch
		adds int
	}
	each := make([]sized, len(targets))
	for i, t := range targets {
		var roots []*sg.Func
		for _, s := range rootsOfTarget(t) {
			roots = append(roots, graph.ByID[s])
		}
		reach := graph.Reach(roots...)
		each[i] = sized{batch{[]target{t}, reach}, beyond(reach, nil)}
	}
	slices.SortStableFunc(each, func(a, b sized) int { return a.adds - b.adds })
	floor := 0
	for fn := range base {
		floor += instructions(fn)
	}
	floor /= baseShare
	var out []batch
	var most, held int
	for _, one := range each {
		if n := len(out) - 1; n >= 0 {
			if more := beyond(one.reach, out[n].reach); held+more <= most {
				held += more
				out[n].targets = append(out[n].targets, one.targets...)
				for fn := range one.reach {
					out[n].reach[fn] = true
				}
				continue
			}
		}
		most, held = max(2*one.adds, floor), one.adds
		out = append(out, one.batch)
	}
	return out
}

func instructions(fn *sg.Func) (n int) {
	for _, b := range fn.Blocks {
		n += len(b.Instrs)
	}
	return n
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
