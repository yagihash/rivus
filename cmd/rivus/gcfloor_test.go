package main

import (
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"testing"
	"time"
)

func resetGC(t *testing.T) {
	t.Helper()
	old := currentPercent()
	base := gcGov.base
	t.Cleanup(func() {
		gcRestore(gcState{base: old})
		gcGov.base = base
	})
}

// currentPercent only reads. Reading with debug.SetGCPercent means writing the value back, which undoes a switch that the
// finalizer of the floor (gcCycleDone) made in between; the switch does not happen again.
func currentPercent() int {
	s := []metrics.Sample{{Name: "/gc/gogc:percent"}}
	metrics.Read(s)
	return int(s[0].Value.Uint64())
}

// below the floor the weaker percent; above it the base one
func TestGCFloor(t *testing.T) {
	resetGC(t)
	t.Setenv("GOGC", "")
	startGC()
	if got := currentPercent(); got != gcWeakPercent {
		t.Fatalf("below the floor: percent %d, want %d", got, gcWeakPercent)
	}
	keep := make([][]byte, 0, 20)
	for i := 0; i < 20; i++ {
		keep = append(keep, make([]byte, 16<<20)) // 320 MB live, over the floor
	}
	deadline := time.Now().Add(20 * time.Second)
	for currentPercent() != gogcDefault && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	runtime.KeepAlive(keep)
	if got := currentPercent(); got != gogcDefault {
		t.Fatalf("above the floor: percent %d, want %d", got, gogcDefault)
	}
	// the base one is what -max-memory sets; a restore of the weak state starts again
	setGCBase(gogcLow)
	if got := currentPercent(); got != gogcLow {
		t.Errorf("above the floor, base changed: percent %d, want %d", got, gogcLow)
	}
	s := gcSave()
	gcRestore(gcState{base: s.base, weak: true})
	if got := currentPercent(); got != gcWeakPercent {
		t.Errorf("restored weak: percent %d, want %d", got, gcWeakPercent)
	}
	gcRestore(s)
	if got := currentPercent(); got != gogcLow {
		t.Errorf("restored: percent %d, want %d", got, gogcLow)
	}
}

// GOGC in the environment wins
func TestGCFloorKeepsGOGCOfTheEnvironment(t *testing.T) {
	resetGC(t)
	debug.SetGCPercent(77)
	t.Setenv("GOGC", "77")
	startGC()
	if got := currentPercent(); got != 77 {
		t.Errorf("GOGC in the environment: percent %d, want 77", got)
	}
}

// below the floor a change of the base percent (-max-memory) does not weaken the weak percent; it is the one that comes back above
func TestGCFloorBaseBelowTheFloor(t *testing.T) {
	resetGC(t)
	gcRestore(gcState{base: gogcDefault, weak: true})
	setGCBase(gogcLow)
	if got := currentPercent(); got != gcWeakPercent {
		t.Fatalf("below the floor, base changed: percent %d, want %d", got, gcWeakPercent)
	}
	if s := gcSave(); s.base != gogcLow || !s.weak {
		t.Errorf("saved state %+v, want base %d weak", s, gogcLow)
	}
}
