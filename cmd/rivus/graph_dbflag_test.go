package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// -db names the graph file of the graph commands as -graph does; naming two different files is refused. "index -flow" writes the flow
// layer without the JSON index, so the file has the same calls as the one "index -taint" writes.
func TestGraphDBFlag(t *testing.T) {
	t.Parallel()
	dir, _ := callgraphGoIndex(t)
	flowDB := filepath.Join(dir, "flow.db")
	runIn(t, binary, dir, nil, "index", "-flow", "-lang", "go", "-db", flowDB, "-C", dir, "./...")
	if info := string(runIn(t, binary, dir, nil, "graph", "info", "-db", flowDB)); !strings.Contains(info, `"flow"`) {
		t.Errorf("index -flow: no flow layer\n%s", info)
	}
	byDB := runIn(t, binary, dir, nil, "graph", "calls", "-db", flowDB)
	byGraph := runIn(t, binary, dir, nil, "graph", "calls", "-graph", flowDB)
	if string(byDB) != string(byGraph) || len(byDB) == 0 {
		t.Errorf("graph calls -db and -graph differ (%d and %d bytes)", len(byDB), len(byGraph))
	}
	if msg := runFail(t, dir, "graph", "calls", "-db", flowDB, "-graph", flowDB+"x"); !strings.Contains(msg, "name different files") {
		t.Errorf("-db and -graph naming two files: %s", msg)
	}
}
