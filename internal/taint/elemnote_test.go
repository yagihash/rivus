package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A flow through the elements of a container that are told apart (a constant index of an array or a slice, an element handed to a
// function, a variadic argument) has no container_element_imprecision note; one through elements that are not told apart (an index
// that is not a constant, a range, a map, a write through the index of another reference) has it (testdata/go/cases/elemnote: a
// function whose name ends in N has no note, one that ends in U has one). The default options are used: the notes do not depend on
// -numeric-taint.
func TestContainerNoteOnlyWhereElementsAreNotToldApart(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/elemnote/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	res := prog.engine(st, rules, DefaultOptions()).Run()
	noted := map[string]bool{}
	for _, f := range res.Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		noted[name] = noted[name] || kindsOf(f.Uncertainties)[KindContainerImprecision]
	}
	var names []string
	for n := range noted {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		switch {
		case strings.HasSuffix(n, "C"):
			t.Errorf("%s: a flow that is not there is reported", n)
		case strings.HasSuffix(n, "N") && noted[n]:
			t.Errorf("%s: a container_element_imprecision note where the elements are told apart", n)
		case strings.HasSuffix(n, "U") && !noted[n]:
			t.Errorf("%s: no container_element_imprecision note where the elements are not told apart", n)
		}
	}
	for _, n := range []string{"PositionN", "StoreN", "ArrayN", "CopyN", "VariadicN", "ParamN", "WholeN",
		"FieldOfElementN", "FieldOfDynamicElementU",
		"DynamicReadU", "DynamicWriteU", "RangeU", "AliasWriteU", "MapU"} {
		if _, ok := noted[n]; !ok {
			t.Errorf("%s: no finding (found: %v)", n, names)
		}
	}
}

func kindsOf(us []*Uncertainty) map[string]bool {
	out := map[string]bool{}
	for _, u := range us {
		out[u.Kind] = true
	}
	return out
}
