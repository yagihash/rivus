package main

import (
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync"
)

// The GC percent has a floor. A small run (the tests of cmd/rivus, the bench) keeps a heap of tens of MB, where the
// collector at the percent made for a large analysis (gogcDefault, or gogcFor at a low memory limit) runs very often and
// spends much of the CPU on it. So while the live heap after a collection is below gcFloorLive the percent is gcWeakPercent;
// from the first collection that finds the live heap at the floor or above, it is the base percent, and stays so. What is
// at stake is bounded: below the floor a heap goal is at most (1+gcWeakPercent/100) times the floor.
// GOGC from the environment turns all of it off.
const (
	gcFloorLive   = 256 << 20
	gcWeakPercent = 300
)

var gcGov struct {
	mu   sync.Mutex
	base int  // the percent above the floor
	weak bool // below the floor: the percent now is gcWeakPercent
	gen  int  // the sentinel chain of this generation is the live one
}

// gcState is what runBatchJob puts back between jobs.
type gcState struct {
	base int
	weak bool
}

// pad keeps the object out of the tiny allocator, which batches objects and may never run a finalizer of one.
type gcSentinel struct {
	gen int
	//lint:ignore U1000 only its size is used: it keeps the object out of the tiny allocator
	pad [32]byte
}

// startGC sets the percent of the start of the process: weak below the floor, gogcDefault above it. GOGC wins.
func startGC() {
	if os.Getenv("GOGC") != "" {
		return
	}
	gcRestore(gcState{base: gogcDefault, weak: true})
}

// setGCBase changes the percent above the floor (-max-memory at a low limit); below the floor the weak one stays.
func setGCBase(p int) {
	gcGov.mu.Lock()
	defer gcGov.mu.Unlock()
	gcGov.base = p
	if !gcGov.weak {
		debug.SetGCPercent(p)
	}
}

// gcSave returns the state to put back with gcRestore.
func gcSave() gcState {
	gcGov.mu.Lock()
	defer gcGov.mu.Unlock()
	if gcGov.base == 0 { // never started (GOGC in the environment): the percent as it is
		p := debug.SetGCPercent(-1)
		debug.SetGCPercent(p)
		return gcState{base: p}
	}
	return gcState{base: gcGov.base, weak: gcGov.weak}
}

// gcRestore puts back a state; a weak one starts a new sentinel chain, which looks at the heap again.
func gcRestore(s gcState) {
	gcGov.mu.Lock()
	defer gcGov.mu.Unlock()
	gcGov.gen++
	gcGov.base, gcGov.weak = s.base, s.weak
	if s.weak {
		debug.SetGCPercent(gcWeakPercent)
		armGCSentinel(gcGov.gen)
	} else {
		debug.SetGCPercent(s.base)
	}
}

// armGCSentinel makes an object whose finalizer runs after a collection: it is how the end of a cycle is seen.
func armGCSentinel(gen int) {
	s := &gcSentinel{gen: gen}
	runtime.SetFinalizer(s, func(s *gcSentinel) { gcCycleDone(s.gen) })
}

func gcCycleDone(gen int) {
	gcGov.mu.Lock()
	defer gcGov.mu.Unlock()
	if gen != gcGov.gen || !gcGov.weak {
		return
	}
	if gcLiveHeap() >= gcFloorLive {
		gcGov.weak = false
		debug.SetGCPercent(gcGov.base)
		return
	}
	armGCSentinel(gen)
}

func gcLiveHeap() uint64 {
	s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
	metrics.Read(s)
	if s[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return s[0].Value.Uint64()
}
