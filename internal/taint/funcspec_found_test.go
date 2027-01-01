package taint

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// A source inside a function that is analysed with function values given reaches the sink that those values lead to
// (testdata/dart/cases/funcspec; the IR is the extractor's output for it), once for each source and sink, whatever the
// number of workers. A closure that nothing gives a value, or only values that do not reach a sink, is not found.
func TestDartSourceInFunctionGivenFunctionValues(t *testing.T) {
	run := func(workers int) (funcs []string, shown string) {
		f, err := os.Open("../../testdata/ir/dart_funcspec.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		prog, err := ir.Read(f)
		if err != nil {
			t.Fatal(err)
		}
		g, err := sg.Build(ir.MemSource(prog))
		if err != nil {
			t.Fatal(err)
		}
		rules := testutil.Layered(t, nil, "../../testdata/dart/cases/funcspec/rules.yaml", "../../testdata/dart/cases/funcspec/rules.rules.yaml")
		res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{Workers: workers}).Run()
		var b strings.Builder
		for _, f := range res.Findings {
			name := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
			funcs = append(funcs, name)
			fmt.Fprintf(&b, "%s %s %d %d", f.ID, name, f.Source.Position.Offset, f.Sink.Position.Offset)
			for _, p := range f.Paths {
				for _, st := range p.StepList() {
					fmt.Fprintf(&b, " %s@%d", st.Func, st.Position.Offset)
				}
			}
			b.WriteString("\n")
		}
		slices.Sort(funcs)
		return funcs, b.String()
	}
	funcs, shown := run(1)
	want := []string{"equalPaths$1", "inside$1", "otherFile$1", "outside", "reaches$1", "twice$1"}
	if !slices.Equal(funcs, want) {
		t.Errorf("findings from %v, want %v\n%s", funcs, want, shown)
	}
	// more than one run: a run can agree by chance
	for range 10 {
		if _, again := run(4); again != shown {
			t.Fatalf("with 4 workers:\n%s\nwith 1:\n%s", again, shown)
		}
	}
}
