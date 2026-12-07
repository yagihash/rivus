package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// The times of index and graph are written for a run that has them, and not for the runs of Go (their output is as before).
func TestGraphTimesInReport(t *testing.T) {
	rep := &Report{OK: true, Shapes: []ShapeResult{
		{Name: "g", Runs: []Run{{N: 10}}},
		{Name: "d", Runs: []Run{{N: 10, IndexMS: 300, CallersMS: 12, PathMS: 9}}},
	}}
	var b bytes.Buffer
	writeGraphTimes(&b, rep)
	if got := b.String(); !strings.Contains(got, "| d | 10 | 300 | 12 | 9 |") || strings.Contains(got, "| g |") {
		t.Errorf("table: %q", got)
	}
	b.Reset()
	writeGraphTimes(&b, &Report{Shapes: []ShapeResult{{Name: "g", Runs: []Run{{N: 10}}}}})
	if b.Len() != 0 {
		t.Errorf("a Go run wrote %q", b.String())
	}
	j, _ := json.Marshal(Run{N: 1})
	if strings.Contains(string(j), "index_ms") {
		t.Errorf("a Go run has index_ms in its JSON: %s", j)
	}
}
