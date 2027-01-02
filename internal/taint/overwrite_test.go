package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A read of a cell of the function does not see a write that a store overwrites before the read on every way to it
// (testdata/go/cases/overwrite): a function whose name ends in F has a flow, one that ends in C has none. The default options
// are used.
func TestCellReadDoesNotSeeOverwrittenWrite(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/overwrite/...")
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
	for _, n := range wantOverwrite {
		if !got[n] {
			t.Errorf("%s: the flow is not found (found: %v)", n, names)
		}
	}
}

var wantOverwrite = []string{
	"CalleeStoresF", "StoredThenWrittenF", "GivenTwiceThenWrittenF",
	"WrittenByStartedCalleeF", "RecoveredF", "RecoveredResultF", "GivenTwiceF", "setFirstShowF", "OneOfTwoF", "WrittenByGoroutineF", "DeepCallF", "DeepStoreF",
	"EitherResultF", "NilResultF", "ModeledResultF",
	"ClosureF", "ClosureTwiceF", "ClosureWritesF", "ClosureEscapesF$1", "ClosureGoF$1", "ClosureBranchF", "ClosureLoopF$1", "AmpF", "FieldF", "BranchF", "AfterF", "LoopF", "LoopBodyF", "PartF",
	"CallReadF", "CallGoF", "CallDeferF", "CallBranchF", "CallTwiceF", "CallOtherFieldF",
	"GivenF", "GivenCallAfterF", "GivenBranchF", "GivenGoroutineF",
	"LoopPrevF",
	"RetSelfLastF", "RetSelfWrittenAfterF", "RetSelfOrOtherF", "RetSelfMaybeF", "RetSelfPartF", "RetSelfGoF", "RetSelfKeptF", "RetSelfBranchF",
	"RetSelfTwoImplF", "RetSelfModeledF", "RetSelfEitherF",
	"RetSelfOwnOrOtherF", "RetSelfOwnOrNilF", "RetSelfOwnBranchF", "RetSelfOwnLoopF", "retSelfOwnThroughF", "show", "RetSelfOwnGoF", "RetSelfOwnSpawnF",
	"absorbFieldF", "absorbSetterF", "absorbFromFieldF", "absorbPartF", "absorbVarAddrF", "absorbPointerF", "absorbCopyF",
}
