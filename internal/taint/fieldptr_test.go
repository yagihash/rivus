package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A pointer copied into a field, an element of a slice or an interface value is the same variable as the original: a write through
// the copy is read from the original (testdata/go/cases/fieldptr: a function whose name ends in F has the flow, one that ends in
// C has none).
func TestWriteThroughCopiedPointerIsReadFromTheOriginal(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/fieldptr/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	found := map[string]bool{}
	for _, f := range res.Findings {
		found[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
	}
	var names []string
	for n := range found {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, "C") {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range []string{"FieldF", "SliceF", "ValueRecvF", "PtrSliceF", "PtrSliceCallF", "IfaceFieldF", "FanoutF", "SliceVarF", "StoreDirectF", "StoreIfaceF", "StoreSliceF", "StoreF", "StoreAggF", "StoreLoopF", "MakeSliceF", "FieldCallF", "ValueRecv2F"} {
		if !found[n] {
			t.Errorf("%s: no finding (found: %v)", n, names)
		}
	}
}
