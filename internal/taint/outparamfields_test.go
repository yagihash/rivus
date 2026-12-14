package taint

import "testing"

// A record that a function writes back through a pointer parameter keeps its fields apart, as one it returns does
// (testdata/go/cases/outparamfields).
func TestOutParamFieldsKept(t *testing.T) { checkCase(t, "outparamfields") }
