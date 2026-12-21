package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// "index -flow -db" writes the flow layer into the file that the graph commands read with -db.
func TestGraphDBFlag(t *testing.T) {
	t.Parallel()
	dir, _ := callgraphGoIndex(t)
	flowDB := filepath.Join(dir, "flow.db")
	runIn(t, binary, dir, nil, "index", "-flow", "-lang", "go", "-db", flowDB, "-C", dir, "./...")
	if info := string(runIn(t, binary, dir, nil, "graph", "info", "-db", flowDB)); !strings.Contains(info, `"flow"`) {
		t.Errorf("index -flow: no flow layer\n%s", info)
	}
}
