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
		{Name: "d", Runs: []Run{{N: 10, IndexMS: i64(300), CallersMS: i64(12), PathMS: i64(9)}}},
		{Name: "z", Runs: []Run{{N: 10, IndexMS: i64(0), CallersMS: i64(0), PathMS: i64(0)}}},
	}}
	var b bytes.Buffer
	writeGraphTimes(&b, rep)
	if got := b.String(); !strings.Contains(got, "| d | 10 | 300 | 12 | 9 |") || strings.Contains(got, "| g |") || !strings.Contains(got, "| z | 10 | 0 | 0 | 0 |") {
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
	j, _ = json.Marshal(Run{N: 1, IndexMS: i64(0), CallersMS: i64(0), PathMS: i64(0)})
	for _, k := range []string{"index_ms", "graph_callers_ms", "graph_path_ms"} {
		if !strings.Contains(string(j), `"`+k+`":0`) {
			t.Errorf("a measured 0 ms lost %s in its JSON: %s", k, j)
		}
	}
}

func i64(v int64) *int64 { return &v }
