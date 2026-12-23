package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// The limit of -stop-memory stops an extractor that hangs when it is asked its version, and nothing is recorded of it.
func TestStopMemoryStopsAHangingVersionCall(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands for the extractor")
	}
	script := filepath.Join(t.TempDir(), "extractor")
	started := script + ".started"
	if err := os.WriteFile(script, []byte("#!/bin/sh\n: > '"+started+"'\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stop := newMemoryStop(1000)
	defer stop.cancel()
	o := &analyzeOpts{dartExtractor: script}
	o.memStop = stop
	go func() {
		// the limit is reached while the call is running
		for range 1000 {
			if _, err := os.Stat(started); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		stop.check(1000)
	}()
	start := time.Now()
	var ended any
	func() {
		defer func() { ended = recover() }()
		o.noteExtractor(langDart)
	}()
	if _, ok := ended.(stopNow); !ok {
		t.Errorf("noteExtractor ended with %v, want the stop", ended)
	}
	// well under dartVersionTimeout, which would end the call too
	if d := time.Since(start); d > dartVersionTimeout/2 {
		t.Errorf("the call ended after %v", d)
	}
	if len(o.extractorChecks) != 0 {
		t.Errorf("recorded: %+v", o.extractorChecks)
	}
}
