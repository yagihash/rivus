package taint

import "testing"

// A write through an interface value received from a channel reaches what the sent value points to
// (testdata/go/cases/chanrecvwrite).
func TestChanRecvWrite(t *testing.T) { checkCase(t, "chanrecvwrite") }
