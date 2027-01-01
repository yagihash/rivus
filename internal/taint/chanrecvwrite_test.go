package taint

import "testing"

// A write through an interface value received from a channel reaches what the sent value points to
// (testdata/go/cases/chanrecvwrite).
func TestChanRecvWrite(t *testing.T) { checkCase(t, "chanrecvwrite") }

// A write through a type assertion of a received value is noted, also where it is followed
// (testdata/go/cases/chanrecvdest).
func TestChanRecvDest(t *testing.T) {
	res, _ := runCase(t, "chanrecvdest")
	checkDestMarks(t, res, "chanrecvdest", 5)
}
