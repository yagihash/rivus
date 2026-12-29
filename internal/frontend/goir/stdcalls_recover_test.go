package goir

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// The table of which functions recover the panic of a method they call (ir.StdCallRecoversPanic) is read by the analysis;
// every function of the runs rows must be one the table was thought through for. The expectation is listed by hand, per
// function: a function of the runs rows that is not in the list fails, so a new package needs a decision here and in
// internal/libfacts.
func TestStdRulesKnowIfTheyRecover(t *testing.T) {
	t.Parallel()
	recovers := map[string]bool{
		"fmt.Print": true, "fmt.Println": true, "fmt.Printf": true, "fmt.Sprint": true, "fmt.Sprintln": true,
		"fmt.Sprintf": true, "fmt.Fprint": true, "fmt.Fprintln": true, "fmt.Fprintf": true, "fmt.Append": true,
		"fmt.Appendln": true, "fmt.Appendf": true, "fmt.Errorf": true,
		"errors.Is": false, "errors.As": false, "errors.Unwrap": false,
		"sort.Sort": false, "sort.Stable": false, "sort.IsSorted": false,
	}
	for sym := range stdRuleTable() {
		want, ok := recovers[sym]
		if !ok {
			t.Errorf("%s is in the runs rows but not in the list of this test: decide whether it recovers (libfacts.RecoveringPackages)", sym)
			continue
		}
		if got := ir.StdCallRecoversPanic(sym); got != want {
			t.Errorf("%s: StdCallRecoversPanic = %v, want %v", sym, got, want)
		}
	}
	for sym := range recovers {
		if _, ok := stdRuleTable()[sym]; !ok {
			t.Errorf("%s is in the list of this test but not in the runs rows", sym)
		}
	}
}
