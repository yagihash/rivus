package model

import (
	"strings"
	"testing"
)

// `through_pointer: true` reads what keep_shape does not, so it is refused without it.
func TestFlowThroughPointer(t *testing.T) {
	parse := func(flow string) error {
		_, err := Parse(strings.NewReader("propagators:\n  - symbol: a.F\n    flows: ["+flow+"]\n"), "t")
		return err
	}
	if err := parse("{from: arg0, to: result, keep_shape: true, through_pointer: true}"); err != nil {
		t.Errorf("with keep_shape: %v", err)
	}
	if parse("{from: arg0, to: result, through_pointer: true}") == nil {
		t.Error("without keep_shape was accepted")
	}
}
