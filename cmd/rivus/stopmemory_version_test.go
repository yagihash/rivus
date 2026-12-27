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
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands for the extractor")
	}
	script := filepath.Join(t.TempDir(), "extractor")
	started := script + ".started"
	if err := os.WriteFile(script, []byte("#!/bin/sh\n: > '"+started+"'\nexec sleep 600\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stop := newMemoryStop(1000)
	defer stop.cancel()
	// the time limit would end the call too: it is far after the bound below
	longVersionTimeouts(t)
	dartVersionTimeout = 10 * time.Minute
	o := withRun(analyzeOpts{dartExtractor: script})
	o.memStop = stop
	reached := make(chan time.Time, 1)
	go func() {
		// the limit is reached while the call is running
		for wait := time.Now(); time.Since(wait) < 2*time.Minute; time.Sleep(10 * time.Millisecond) {
			if _, err := os.Stat(started); err == nil {
				break
			}
		}
		reached <- time.Now()
		stop.check(1000)
	}()
	var ended any
	func() {
		defer func() { ended = recover() }()
		o.noteExtractor(langDart)
	}()
	if _, ok := ended.(stopNow); !ok {
		t.Errorf("noteExtractor ended with %v, want the stop", ended)
	}
	// counted from the reach of the limit: how long the script took to start is not what is checked
	if d := time.Since(<-reached); d > time.Minute {
		t.Errorf("the call ended %v after the limit was reached", d)
	}
	if len(o.extractorChecks) != 0 {
		t.Errorf("recorded: %+v", o.extractorChecks)
	}
}
