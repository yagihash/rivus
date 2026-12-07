package taint

import "testing"

// A closure that is made and called in one function, but reaches the call through a φ, a slice, a map or a channel: the
// values it captured are bound at the call (G18, scripts/bench/capture-unbound.md).
func TestClosureBoundThroughContainers(t *testing.T) { checkCase(t, "closurebind") }
