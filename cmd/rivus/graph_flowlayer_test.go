package main

import (
	"encoding/json"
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

// The analysis records the call that applies a closure, and `graph calls` says on that call's line where the closure it was followed
// with is made (made_at). Two method values of one method (HandleA$bound, HandleB$bound) are made on one line of Main: each call
// gets its own make site, and none gets the other's. One method value made in two places and applied by one call lists both, in the order of file, line and column. The graph without the analysis has no made_at.
func TestGraphCallsMadeAt(t *testing.T) {
	t.Parallel()
	dir := driftAbs(t, "testdata", "go")
	tmp := t.TempDir()
	structure := filepath.Join(tmp, "s.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-graph", structure, "./cases/capstop", "./cases/paramshare/...", "./cases/capmadeat")
	analyzed := filepath.Join(tmp, "a.db")
	runIn(t, binary, dir, nil, "analyze", "-lang", "go", "-rules", "rules.yaml", "-graph", analyzed, "./cases/capstop", "./cases/paramshare/...", "./cases/capmadeat")
	madeAt := func(db string) map[string]string { // callee ID suffix -> made_at
		got := map[string]string{}
		out := string(runIn(t, binary, dir, nil, "graph", "calls", "-graph", db))
		for _, l := range strings.Split(out, "\n") {
			var line struct {
				Callee *struct{ ID string } `json:"callee"`
				MadeAt []string             `json:"made_at"`
			}
			if l == "" || json.Unmarshal([]byte(l), &line) != nil || line.Callee == nil || len(line.MadeAt) == 0 {
				continue
			}
			got[line.Callee.ID] = strings.Join(line.MadeAt, ",")
		}
		return got
	}
	if got := madeAt(structure); len(got) != 0 {
		t.Errorf("index: the graph without the analysis has made_at: %v", got)
	}
	got := madeAt(analyzed)
	for suffix, want := range map[string]string{
		"capstop.Stopped$1":           "cases/capstop/capstop.go:137:17",
		"bound.Server).HandleA$bound": "cases/paramshare/bound/bound.go:20:23",
		"bound.Server).HandleB$bound": "cases/paramshare/bound/bound.go:20:34",
		// one wrapper made in two places and applied by one call: both places, in the order of line
		"capmadeat.Server).HandleA$bound": "cases/capmadeat/capmadeat.go:19:10,cases/capmadeat/capmadeat.go:23:10",
	} {
		found := false
		for id, at := range got {
			if strings.HasSuffix(id, suffix) {
				found = true
				if at != want {
					t.Errorf("%s: made_at %q, want %q", id, at, want)
				}
			}
		}
		if !found {
			t.Errorf("no call line with made_at reaches %s: %v", suffix, got)
		}
	}
}
