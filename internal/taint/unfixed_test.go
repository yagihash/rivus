package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A write to a place that an index or a pointer does not fix is noted, and the flow is kept (testdata/go/cases/unfixed: a
// function whose name ends in U has a note, one that ends in N has none).
func TestPlacesThatAreNotFixedAreNoted(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/unfixed/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	noted := map[string]bool{}
	for _, f := range res.Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		k := kindsOf(f.Uncertainties)
		noted[name] = noted[name] || k[KindContainerImprecision] || k[KindPointerAlias]
	}
	for _, name := range []string{"SwapU", "SwapThroughTempU", "ReverseU", "CopyOntoItselfU", "AppendOntoItselfU",
		"SwapThroughChoiceU",
		"WalkedWriteU", "WalkedThroughChoiceU", "WalkedIndexWriteU", "OtherArrayN", "AppendValueN", "ChosenWriteN", "LoopNewN"} {
		got, ok := noted[name]
		switch {
		case !ok:
			t.Errorf("%s: no finding", name)
		case got != strings.HasSuffix(name, "U"):
			t.Errorf("%s: noted = %v", name, got)
		}
	}
}
