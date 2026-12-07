package taint

import "testing"

// What a method that the standard library calls returns goes into the result of the function (fmt.Sprint*, Errorf,
// Fprint*, errors.Unwrap): a String() or Error() that returns a source reaches a sink that takes the result.
func TestCaseStdCallsRet(t *testing.T) { checkCase(t, "stdcallsret") }
