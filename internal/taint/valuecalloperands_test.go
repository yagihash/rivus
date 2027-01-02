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

// The operands of a call of a function value are read in the order of the parameters, without the value that is called
// (testdata/go/cases/valuecalloperands).
func TestOperandsOfACallOfAFunctionValue(t *testing.T) { checkCase(t, "valuecalloperands") }

// The same in Dart (testdata/dart/cases/valuecallalias; the IR is the extractor's output for it): a function whose name
// ends in F has a flow, one that ends in C has none.
func TestDartAliasThroughCallOfAFunctionValue(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_valuecallalias.jsonl")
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
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/valuecallalias/rules.yaml", "../../testdata/dart/cases/valuecallalias/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	var got []string
	for _, f := range res.Findings {
		got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:])
	}
	slices.Sort(got)
	got = slices.Compact(got)
	if want := []string{"capturedF", "literalF", "parameterF", "tearOffF", "variableF"}; !slices.Equal(got, want) {
		t.Errorf("findings in %v, want %v", got, want)
	}
}
