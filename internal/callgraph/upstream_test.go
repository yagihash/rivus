package callgraph

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/callgraph"
	upstream "golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/yagihash/rivus/internal/callgraph/vta"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/testutil"
)

// The copy of VTA in internal/callgraph/vta gives every call the callees that
// the VTA of x/tools gives it, in both runs that BuildGoOn makes, but for the calls that asUpstream names.
func TestCopyOfVTACalleesAsUpstream(t *testing.T) {
	module := func(name, source string) string {
		dir := t.TempDir()
		for file, text := range map[string]string{"go.mod": "module example.com/" + name + "\n\ngo 1.27\n", name + ".go": source} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	fixtures := map[string]string{"shapes": module("shapes", shapes), "cases": testutil.Testdata(), "many": module("many", manyShapes(40))}
	for _, name := range []string{"go-curated", "zoo-go"} {
		fixtures[name] = filepath.Join(testutil.Testdata(), "..", name)
	}
	for name, dir := range fixtures {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compared := false
			p, err := gossa.Load(dir, []string{"./..."}, gossa.Options{WithLifted: true, OnLifted: func(prog *ssa.Program) any {
				compareWithUpstream(t, prog)
				compared = true
				return nil
			}})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.LoadErrors) != 0 {
				t.Fatalf("load errors: %v", p.LoadErrors)
			}
			if !compared {
				t.Fatal("no program was compared")
			}
		})
	}
}

func compareWithUpstream(t *testing.T, prog *ssa.Program) {
	t.Helper()
	funcs := ssautil.AllFunctions(prog)
	got, want := vta.CallGraph(funcs, nil), upstream.CallGraph(funcs, nil)
	compareGraphs(t, "first run", got, want)
	compareGraphs(t, "second run", vta.CallGraph(funcs, got), upstream.CallGraph(funcs, want))
}

// compareGraphs compares the callees of each call. The order of the edges is
// not fixed (the builders walk maps), so each list is sorted by name.
func compareGraphs(t *testing.T, run string, got, want *callgraph.Graph) {
	t.Helper()
	callees := func(g *callgraph.Graph) map[ssa.CallInstruction][]*ssa.Function {
		out := map[ssa.CallInstruction][]*ssa.Function{}
		for _, n := range g.Nodes {
			for _, e := range n.Out {
				out[e.Site] = append(out[e.Site], e.Callee.Func)
			}
		}
		return out
	}
	// functions can share a name, so the two sides are matched as sets of
	// functions, and the names are only what is shown
	ids := func(fns []*ssa.Function) []string {
		var out []string
		for _, f := range fns {
			out = append(out, gossa.FuncID(f))
		}
		slices.Sort(out)
		return out
	}
	same := func(a, b []*ssa.Function) bool {
		count := map[*ssa.Function]int{}
		for _, f := range a {
			count[f]++
		}
		for _, f := range b {
			count[f]--
		}
		for _, n := range count {
			if n != 0 {
				return false
			}
		}
		return true
	}
	g, w := callees(got), callees(want)
	for site := range g {
		if _, ok := w[site]; !ok {
			w[site] = nil
		}
	}
	dynamic := 0
	for site, fns := range w {
		if !same(g[site], fns) && !asUpstream(site, g[site], fns) {
			t.Errorf("%s: %s: %s: callees %v, upstream %v", run, gossa.FuncID(site.Parent()), site, ids(g[site]), ids(fns))
		}
		if site.Common().StaticCallee() == nil {
			dynamic++
		}
	}
	if dynamic == 0 {
		t.Errorf("%s: no call through an interface or a function value was compared", run)
	}
	if len(got.Nodes) != len(want.Nodes) {
		t.Errorf("%s: %d functions in the graph, upstream %d", run, len(got.Nodes), len(want.Nodes))
	}
}
