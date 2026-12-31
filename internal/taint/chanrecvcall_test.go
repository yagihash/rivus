package taint

import "testing"

// What a function or a method returns is followed when the value it is called on was received from a channel by a
// range or with ok (testdata/go/cases/chanrecvcall).
func TestChanRecvCall(t *testing.T) { checkCase(t, "chanrecvcall") }
