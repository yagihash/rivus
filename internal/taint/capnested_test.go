package taint

import "testing"

// A value that a closure captured by way of another captured closure reaches the sink, also when the summary of the
// closure that reads both was joined with an earlier one.
func TestCapturedOfACapturedClosureSurvivesTheJoin(t *testing.T) { checkCase(t, "capnested") }
