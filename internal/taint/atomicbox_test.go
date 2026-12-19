package taint

import "testing"

// A value stored in atomic.Pointer, atomic.Value or sync.Pool, or written to an io.Pipe, comes out of the same box.
func TestAtomicBoxFlows(t *testing.T) { checkCase(t, "atomicbox") }
