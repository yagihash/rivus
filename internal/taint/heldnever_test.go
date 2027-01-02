package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

var heldNeverShapes = []string{
	"literalC", "constructorC", "twoCallsC", "climbC", "funcFieldC", "emit", "givenC",
	"oneOfTwoF", "replacedF", "recursionSwapF", "recursionF", "recursionNewF", "LibraryF", "funcValueF", "goF", "deferF", "methodF", "deadRecursionF",
	"closureCaptureF", "forwardedF", "holderCopiedF", "conditionalMethodValueF", "bothWaysF",
}

// A flow with the source and the sink below one function is left out only when every call of the function is seen and
// passes an object that cannot take its way.
func TestFindingOfNoCallIsLeftOut(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/heldnever/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	checkReceivers(t, res, heldNeverShapes)
}

// testdata/ir/dart_heldnever.jsonl is the IR that rivus-dart gives for testdata/dart/cases/heldnever.
func TestFindingOfNoCallIsLeftOutInDart(t *testing.T) {
	checkReceivers(t, runDartCase(t, "heldnever"), []string{
		"_literalC", "_constructorC", "_twoCallsC", "_climbC", "_funcFieldC", "_emit", "_givenC",
		"_oneOfTwoF", "_replacedF", "_recursionSwapF", "_recursionF", "_recursionNewF", "libraryF", "_funcValueF",
		"_dynamicF", "redirectedF", "methodF", "_deadRecursionF", "_closureCaptureF", "_forwardedF", "_cascadeF",
		"_conditionalMethodValueF", "_bothWaysF", "_positionalF", "_namedF", "_fieldF", "_listedF",
	})
}

// testdata/ir/dart_heldskip.jsonl is the IR of testdata/dart/cases/heldskip made with RIVUS_DART_FAIL_IN=_brokenCaller:
// the caller that passes B is left out.
func TestFindingWithACallerLeftOutIsKeptInDart(t *testing.T) {
	checkReceivers(t, runDartCase(t, "heldskip"), []string{"_skippedF"})
}
