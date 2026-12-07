package taint

import "testing"

// The functions of the standard library that call code of the program on what they are given: one case for each kind
// of the table (stdFmt, stdChain, stdMethods, stdFuncs), the value reaches the sink in the method or function that the
// standard library calls (testdata/go/cases/stdcalls).
func TestCaseStdCalls(t *testing.T) { checkCase(t, "stdcalls") }
