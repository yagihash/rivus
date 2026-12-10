package taint

import "testing"

// A write to a field of an object held in a container, through an element of the container, reaches the object
// (testdata/go/cases/elemfield).
func TestElemFieldWrite(t *testing.T) { checkCase(t, "elemfield") }
