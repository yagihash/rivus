package builtin_test

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The built-in rules say that the variables that are only written (the standard streams, the sink of abi.Escape)
// hold nothing, so that writing to them does not enter the summaries of the functions above.
func TestBuiltinGlobalsHoldNothing(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	r := model.Merge(sets...)
	for _, sym := range []string{"os.Stderr", "os.Stdout", "internal/abi.escapeSink"} {
		if !r.HoldsNothing(sym) {
			t.Errorf("%s should hold nothing", sym)
		}
	}
	if r.HoldsNothing("os.Stdin") {
		t.Error("os.Stdin holds data")
	}
}
