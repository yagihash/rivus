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

// A closure that is given to another function is applied where it is made (assumed_call), and the path of a finding says "call <closure>"
// there. The make site is not a call: no graph has a call or an edge (kind context) from the function that made the closure to it, and
// the closure is the refs row of the kind closure.
func TestGraphAssumedCallEdge(t *testing.T) {
	t.Parallel()
	dir := driftAbs(t, "testdata", "go")
	tmp := t.TempDir()
	hasEdge := func(db string) bool {
		out := string(runIn(t, binary, dir, nil, "graph", "calls", "-graph", db))
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, `"caller":"(*example.com/cases/cases/capcell.engine).run"`) &&
				strings.Contains(l, `"id":"(*example.com/cases/cases/capcell.engine).run$1"`) {
				return true
			}
		}
		return false
	}
	structure := filepath.Join(tmp, "s.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-graph", structure, "./cases/capcell")
	analyzed := filepath.Join(tmp, "a.db")
	runIn(t, binary, dir, nil, "analyze", "-lang", "go", "-rules", "rules.yaml", "-graph", analyzed, "./cases/capcell")
	for name, db := range map[string]string{"index": structure, "analyze -graph": analyzed} {
		if hasEdge(db) {
			t.Errorf("%s: the make site of run$1 is a call (an edge from run)", name)
		}
		out := string(runIn(t, binary, dir, nil, "graph", "callees", "--refs", "--depth", "1", "-graph", db, "(*example.com/cases/cases/capcell.engine).run"))
		if !strings.Contains(out, `"ref_kind":"closure"`) {
			t.Errorf("%s: run has no reference of the kind closure to run$1:\n%s", name, out)
		}
	}
}
