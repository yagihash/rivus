package model

import (
	"strings"
	"testing"
)

// `bare: true` goes with a plain flow only: the shapes that carry cells, and a source that names a part, are refused.
func TestFlowBare(t *testing.T) {
	parse := func(flow string) error {
		_, err := Parse(strings.NewReader("propagators:\n  - symbol: a.F\n    flows: ["+flow+"]\n"), "t")
		return err
	}
	if err := parse("{from: recv, to: result, bare: true}"); err != nil {
		t.Errorf("a plain bare flow: %v", err)
	}
	for _, bad := range []string{
		"{from: arg0, to: result, bare: true, keep_shape: true}",
		"{from: arg0, to: result, bare: true, alias: true}",
		"{from: arg0, to: result, bare: true, same_shape: true}",
		"{from: recv.value, to: result, bare: true}",
	} {
		if parse(bad) == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}
