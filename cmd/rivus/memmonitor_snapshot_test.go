package main

import (
	"sync"
	"testing"
)

// snapshot (the phase lines of -verbose) runs beside the sampling goroutine and stop: under -race this finds a shared read.
func TestMemMonitorSnapshotConcurrent(t *testing.T) {
	m := startMemMonitor(nil)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if r := m.snapshot(); r.PeakBytes <= 0 || r.GCCPUFraction < 0 || r.GCCPUFraction > 1 {
					t.Errorf("bad snapshot %+v", r)
					return
				}
			}
		}()
	}
	wg.Wait()
	if r := m.stop(); r.PeakBytes <= 0 {
		t.Fatalf("stop: %+v", r)
	}
}
