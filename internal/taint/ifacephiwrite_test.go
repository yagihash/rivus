package taint

import "testing"

// A write through an interface variable that holds a different object in each branch is a write to each of them.
func TestWriteThroughAnInterfaceOfSeveralObjects(t *testing.T) { checkCase(t, "ifacephiwrite") }
