package taint

import "testing"

// A call through an interface that holds a pointer finds the flows of the pointer's target and keeps the fields apart
// (testdata/go/cases/recvboxed).
func TestRecvBoxedFields(t *testing.T) { checkCase(t, "recvboxed") }
