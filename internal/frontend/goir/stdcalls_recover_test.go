package goir

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The table of which functions recover the panic of a method they call (ir.StdCallRecoversPanic) is read by the analysis;
// every function of stdRules must be one the table was thought through for: fmt recovers, errors and sort do not.
func TestStdRulesKnowIfTheyRecover(t *testing.T) {
	for sym := range stdRules {
		want := strings.HasPrefix(sym, "fmt.")
		if got := ir.StdCallRecoversPanic(sym); got != want {
			t.Errorf("%s: StdCallRecoversPanic = %v; a new package in stdRules needs a decision in internal/ir/stdrecover.go", sym, got)
		}
	}
}
