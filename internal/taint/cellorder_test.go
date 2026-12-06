package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A read of a cell of the function does not see a write that runs only after it (testdata/go/cases/cellorder): a function
// whose name ends in F has a flow, one that ends in C has none. A write that can run before the read again (a loop), and a
// cell whose address leaves the function (a call, a closure, a goroutine), keep the flow that is. The default options are
// used: the elements are strings, so it is not the numeric-taint option that decides.
func TestCellReadDoesNotSeeLaterWrite(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/cellorder/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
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
	for _, n := range wantCellOrder {
		if !got[n] {
			t.Errorf("%s: the flow is not found (found: %v)", n, names)
		}
	}
}

var wantCellOrder = []string{
	"ArrayCopyF", "MethodValueF", "LoopCopyF", "BranchF", "EscapedF", "GoroutineF", "CapturedF", "AddrWriteF",
}
