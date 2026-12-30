package taint

import "testing"

// A writer put into a struct made here and written through its field is the writer that was put there.
func TestWriteThroughAWriterPutIntoAMadeStruct(t *testing.T) {
	checkCase(t, "boxwriter")
}
