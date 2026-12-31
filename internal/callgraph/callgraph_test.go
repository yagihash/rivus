package callgraph

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/testutil"
)

// shapes has the calls whose candidates come from the class hierarchy analysis
// in different ways: through an interface (also an embedded one and one with an
// unexported method), of a method value and a method expression, of a generic
// function and type, and of a range-over-func iterator.
const shapes = `package shapes

import (
	"iter"
	"sort"
)

type I interface{ M(string) string }
type J interface {
	I
	n()
}

type A struct{}
type B struct{}

func (A) M(s string) string  { return s }
func (A) n()                 {}
func (*B) M(s string) string { return "b" + s }
func (*B) n()                {}

func Invoke(i I, j J) string { j.n(); return i.M("x") + j.M("y") }

func Values(a A, b *B) string {
	f := a.M
	if b != nil {
		f = b.M
	}
	g := A.M
	h := I.M
	return f("x") + g(a, "y") + h(b, "z")
}

type Box[T I] struct{ v T }

func (b Box[T]) Run(f func(T) string) string { return f(b.v) + b.v.M("g") }

func Map[T, U any](in []T, f func(T) U) (out []U) {
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

func Generics(a A, b *B) []string {
	_ = Box[A]{a}.Run(func(a A) string { return a.M("1") })
	_ = Box[*B]{b}.Run(func(b *B) string { return b.M("2") })
	_ = Map([]int{1}, func(int) int { return 0 })
	return Map([]string{"s"}, a.M)
}

func All(xs []string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, x := range xs {
			if !yield(x) {
				return
			}
		}
	}
}

func Ranges(xs []string, i I) (out string) {
	for x := range All(xs) {
		out += i.M(x)
	}
	for x := range All(xs) {
		defer func() { out += x }()
	}
	sort.Slice(xs, func(a, b int) bool { return xs[a] < xs[b] })
	return out
}
`

// The graph that BuildGoOn makes is the one that VTA makes of the edges of
// cha.CallGraph.
func TestBuildGoOnCalleesAsFromCHAGraph(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module example.com/shapes\n\ngo 1.27\n", "shapes.go": shapes} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, dir := range map[string]string{"shapes": dir, "cases": testutil.Testdata()} {
		t.Run(name, func(t *testing.T) {
			p, err := gossa.Load(dir, []string{"./..."}, gossa.Options{WithLifted: true, OnLifted: func(prog *ssa.Program) any {
				compareWithCHAGraph(t, prog)
				return nil
			}})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.LoadErrors) != 0 {
				t.Fatalf("load errors: %v", p.LoadErrors)
			}
		})
	}
}

func compareWithCHAGraph(t *testing.T, prog *ssa.Program) {
	t.Helper()
	// first, on the program as it was built: asking for the functions can add to it
	got := BuildGoOn(prog)
	initial := cha.CallGraph(prog)
	funcs := ssautil.AllFunctions(prog)
	want := newGraph(vta.CallGraph(funcs, vta.CallGraph(funcs, initial)))

	// functions can share a name, so the order among them is not compared
	ids := func(fns []*ssa.Function) []string {
		var out []string
		for _, f := range fns {
			out = append(out, gossa.FuncID(f))
		}
		slices.Sort(out)
		return out
	}
	dynamic := 0
	for fn := range funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				ci, ok := in.(ssa.CallInstruction)
				if !ok {
					continue
				}
				g, w := ids(got.Callees(ci)), ids(want.Callees(ci))
				if !asUpstream(ci, g, w) {
					t.Errorf("%s: %s: callees %v, from the graph of CHA %v", gossa.FuncID(fn), ci, g, w)
				}
				if ci.Common().StaticCallee() == nil && len(w) > 0 {
					dynamic++
				}
			}
		}
	}
	if dynamic == 0 {
		t.Error("no call through an interface or a function value was compared")
	}
}
