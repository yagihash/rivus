package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The graph says whether it was written with the result of the taint analysis (the layer "flow"): the structure-only index does not
// have it, and "rivus index -taint" and "rivus analyze -graph" do. The calls of function values that were not followed are told
// apart from the calls that have no callee only by it, so a reader of the graph can say why.
func TestGraphFlowLayer(t *testing.T) {
	t.Parallel()
	dir, structure := callgraphGoIndex(t)
	flowIndex := filepath.Join(dir, "f.db")
	runIn(t, binary, dir, nil, "index", "-o", filepath.Join(dir, "f.json"), "-lang", "go", "-graph", flowIndex, "-C", dir, "./...")
	flowAnalyze := filepath.Join(dir, "a.db")
	runIn(t, binary, dir, nil, "analyze", "-lang", "go", "-graph", flowAnalyze, "-C", dir, "./...")
	for _, c := range []struct {
		name, db string
		flow     bool
	}{{"index", structure, false}, {"index -taint", flowIndex, true}, {"analyze -graph", flowAnalyze, true}} {
		info := string(runIn(t, binary, dir, nil, "graph", "info", "-graph", c.db))
		if got := strings.Contains(info, `"flow"`); got != c.flow {
			t.Errorf("%s: flow layer present = %v, want %v\n%s", c.name, got, c.flow, info)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "f.json")); err != nil {
		t.Errorf("index -o wrote no JSON index: %v", err)
	}
}
