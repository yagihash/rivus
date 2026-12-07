package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The functions of the standard library that call code of the program on what they are given: one case for each kind
// of the table (stdFmt, stdChain, stdMethods, stdFuncs), the value reaches the sink in the method or function that the
// standard library calls (testdata/go/cases/stdcalls).
func TestCaseStdCalls(t *testing.T) { checkCase(t, "stdcalls") }

// The type of an operand of fmt is not known: the call says that it may call methods that rivus cannot tell
// (dynamic_dispatch), and the finding goes through the call (it is not cut there). The note is
// one of the result, at the call; it is not on the path of the finding.
func TestCaseStdCallsUnknownOperand(t *testing.T) {
	res, _ := runCase(t, "stdcalls")
	found := false
	for _, u := range res.Uncertainties {
		if u.Kind == KindDynamicDispatch && u.Symbol == "fmt.Sprint" && strings.Contains(u.Detail, "type of the operand is not known") {
			found = true
		}
	}
	if !found {
		t.Error("no dynamic_dispatch of fmt.Sprint for the operand of unknown type")
	}
	for _, f := range res.Findings {
		if strings.Contains(f.Sink.Snippet, "@sink(std_unknown)") {
			return
		}
	}
	t.Error("the finding through an operand of unknown type is missing (cut at the call)")
}

// A function of the table that does not recover the panic of the method it calls throws it to its caller; fmt does not
// (ir.StdCallRecoversPanic). The Go extractor draws no exception edge yet, so the table is pinned here, not its flow.
func TestStdCallRecoversPanic(t *testing.T) {
	for sym, want := range map[string]bool{"fmt.Println": true, "fmt.Errorf": true, "sort.Sort": false, "sort.Stable": false, "errors.Is": false, "errors.As": false} {
		if got := ir.StdCallRecoversPanic(sym); got != want {
			t.Errorf("StdCallRecoversPanic(%s) = %v, want %v", sym, got, want)
		}
	}
}
