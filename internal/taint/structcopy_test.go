package taint

import "testing"

// A pointer that was put into a struct or an array held by value is followed through its copies, the calls that take it by
// value and the constructors that hand it back by value. The sinks with no mark read another object or another field.
func TestWriteThroughAPointerInAStructValue(t *testing.T) {
	checkCase(t, "structcopy")
}
