package main

import (
	"io"
	"os"
	"regexp"
	"testing"
)

// -v prints, for each phase, the heap and the peak, the largest live heap and the share of the collector.
func TestPhaseTimerVerboseLine(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	mon := startMemMonitor(nil)
	o := withRun(analyzeOpts{verbose: true})
	phase := o.phaseTimer(mon)
	phase("load")
	mon.stop()
	os.Stderr = old
	w.Close()
	b, _ := io.ReadAll(r)
	re := regexp.MustCompile(`^rivus: load +\S+  \(heap \d+ MB, phase peak \d+ MB, peak \d+ MB, live max \d+ MB, gc \d+\.\d{3}\)\n$`)
	if !re.Match(b) {
		t.Errorf("unexpected -v line: %q", b)
	}

	// without -v nothing is printed
	r, w, _ = os.Pipe()
	os.Stderr = w
	(withRun(analyzeOpts{})).phaseTimer(nil)("load")
	os.Stderr = old
	w.Close()
	if b, _ := io.ReadAll(r); len(b) != 0 {
		t.Errorf("printed without -v: %q", b)
	}
}
