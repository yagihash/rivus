package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The elements of an array or a slice that a constant index names are told apart (testdata/go/cases/constidx): a
// function whose name ends in F has a flow, one that ends in C has none. The other cases (an index that is not a
// constant, a constant beyond the bound, a sub-slice, the elements given to a function) must keep the flow that is.
func TestConstantIndexesAreToldApart(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/constidx/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	opts := DefaultOptions()
	got := map[string]bool{}
	for _, f := range prog.engine(st, rules, opts).Run().Findings {
		got[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, "C") {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range wantConstIdx {
		if !got[n] {
			t.Errorf("%s: the flow is not found (found: %v)", n, names)
		}
	}
}

var wantConstIdx = []string{
	"PositionF", "ArrayF", "ArrayCopyF", "StoreF", "DynamicWriteF", "DynamicReadF", "FarF", "RangeF", "AppendF",
	"ElementAddressF", "SubSliceReadF", "SubSliceWriteF", "PrefixWriteF", "ParamReadF",
	"ParamWriteF", "ParamSubSliceF", "ReturnSubSliceF", "FieldSubSliceF", "VariadicF", "AppendOnlyF", "AppendOnly1F", "SortF", "AppendLit0F",
	"SubSubSliceF", "SubSubSliceReadF", "SubSliceLoopF", "SubSliceVariableF", "SubSliceFarF", "SubSliceIndexF", "SubSliceCopyF",
	"AppendKnownF", "AppendKnownKeepsF", "AppendSpreadF", "AppendTwiceF", "AppendVariableF", "AppendTwoLengthsF", "AppendMakeF", "AppendNilStartF", "AppendLoopKnownF",
}
