package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// A `yield* inner(v)` in a sync* generator that a loop runs: the graph has no line for the call (the body of inner runs in the
// loop), so the path of the analysis shows the hop at the loop. Every hop of every path of seqorder is an edge of the graph, and
// the hops of the yield* cases go from the loop into inner, with the place of the yield* in the step's text.
func TestDartYieldStarHopIsAtTheLoop(t *testing.T) {
	t.Parallel()
	res := driftDart(t, "seqorder")
	for _, v := range res.Violations {
		if v.Invariant == graphcheck.HopIsEdge {
			t.Errorf("a hop of a path that is not an edge of the graph: %+v", v)
		}
	}
	dir := driftAbs(t, "testdata", "dart", "cases", "seqorder")
	var doc struct {
		Findings []struct {
			Paths []struct {
				Steps []struct{ Func, Desc string }
			}
		}
	}
	extractor := driftAbs(t, "extractor", "dart")
	env := []string{"RIVUS_DART_EXTRACTOR=" + os.Getenv("RIVUS_DART") + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	if err := json.Unmarshal(runIn(t, binary, dir, env, "analyze", "-lang", "dart", "-rules", "rules.yaml", "./..."), &doc); err != nil {
		t.Fatal(err)
	}
	moved := 0
	for _, f := range doc.Findings {
		for _, p := range f.Paths {
			for i, s := range p.Steps {
				if !strings.Contains(s.Desc, "yield* at ") {
					continue
				}
				moved++
				if strings.Contains(s.Func, "$") || !strings.HasPrefix(s.Desc, "call ") || i == 0 || p.Steps[i-1].Func != s.Func {
					t.Errorf("the moved hop is not in the function that holds the loop, after its call: %+v (before: %+v)", s, p.Steps[:i])
				}
			}
		}
	}
	if moved == 0 {
		t.Error("no hop was moved to the loop")
	}
}
