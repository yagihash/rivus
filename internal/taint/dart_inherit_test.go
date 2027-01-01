package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// An object of a class that only inherits a method runs the inherited body (ir.Callee.Inherit) and no override, in the
// function that made it and in one it is passed to. Without what the class inherits, every override stays.
func TestDartInheritedMethodRunsNoOverride(t *testing.T) {
	run := func(inherit bool) []string {
		f, err := os.Open("../../testdata/ir/dart_inherit.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		prog, err := ir.Read(f)
		if err != nil {
			t.Fatal(err)
		}
		if !inherit {
			for _, fn := range prog.Funcs {
				for i := range fn.Blocks[0].Instrs {
					if c := fn.Blocks[0].Instrs[i].Callee; c != nil {
						c.Inherit = nil
					}
				}
			}
		}
		g, err := sg.Build(ir.MemSource(prog))
		if err != nil {
			t.Fatal(err)
		}
		rules := testutil.Layered(t, nil, "../../testdata/ir/dart_inherit.model.yaml", "../../testdata/ir/dart_inherit.rules.yaml")
		res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
		var found []string
		for _, f := range res.Findings {
			found = append(found, f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:])
		}
		slices.Sort(found)
		return slices.Compact(found)
	}
	if got, want := run(true), []string{"acrossHeir", "acrossQuiet", "inHeir", "inQuiet"}; !slices.Equal(got, want) {
		t.Errorf("findings from %v, want %v", got, want)
	}
	if got, want := run(false), []string{"acrossHeir", "acrossQuiet", "acrossSilent", "inHeir", "inQuiet", "inSilent"}; !slices.Equal(got, want) {
		t.Errorf("without inherit: findings from %v, want %v", got, want)
	}
}
