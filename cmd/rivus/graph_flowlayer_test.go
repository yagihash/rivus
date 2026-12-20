package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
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
// there. The make site is not a call: the graph has no call or edge for it, and the closure is the refs row of the kind closure. The
// calls of the structure layer that reach the closure (valuecalls resolved them from the real callers) are joined to that row by
// edge_contexts, only in the graph written after the analysis.
func TestGraphAssumedCallEdge(t *testing.T) {
	t.Parallel()
	dir := driftAbs(t, "testdata", "go")
	tmp := t.TempDir()
	const maker, closure = "(*example.com/cases/cases/capcell.engine).run", "(*example.com/cases/cases/capcell.engine).run$1"
	// the calls that reach the closure, and the closures that they are joined to
	joined := func(db string) (calls, contexts int, madeBy []string) {
		d, err := graphdb.Open(db)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		f, err := d.FuncRowByFID(closure)
		if err != nil || f == nil {
			t.Fatalf("%s: no function %s: %v", db, closure, err)
		}
		in, err := d.InEdges(f.ID, graphdb.AllEdges)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range in {
			if e.Kind == graphdb.KindContext && e.From != f.ID {
				if from, _ := d.FuncByID(e.From); from != nil && from.FID == maker {
					t.Errorf("%s: the make site of %s is a call (an edge of the flow layer from %s)", db, closure, maker)
				}
			}
			cs, err := d.EdgeContexts(e.CallSite, closure)
			if err != nil {
				t.Fatal(err)
			}
			calls++
			contexts += len(cs)
			for _, c := range cs {
				madeBy = append(madeBy, c.Owner)
			}
		}
		return
	}
	structure := filepath.Join(tmp, "s.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-graph", structure, "./cases/capcell")
	analyzed := filepath.Join(tmp, "a.db")
	runIn(t, binary, dir, nil, "analyze", "-lang", "go", "-rules", "rules.yaml", "-graph", analyzed, "./cases/capcell")
	if _, n, _ := joined(structure); n != 0 {
		t.Errorf("the structure-only index has %d edge_contexts rows", n)
	}
	calls, n, made := joined(analyzed)
	if calls == 0 || n == 0 {
		t.Fatalf("analyze -graph: %d calls reach %s, %d are joined to a closure", calls, closure, n)
	}
	for _, o := range made {
		if o != maker {
			t.Errorf("a call that reaches %s is joined to a closure made by %s, want %s", closure, o, maker)
		}
	}
}
