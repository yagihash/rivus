package taint

import "testing"

// A caller whose argument is not nil has no flow of the value the function takes where it is given none
// (testdata/go/cases/nilpass): also through functions that only pass the argument on. An argument that may be nil keeps it, as does an
// element a callback is given.
func TestAnArgumentThatIsNotNil(t *testing.T) {
	checkSides(t, "nilpass", "GivenC", "OtherOrderC", "RelayedC", "FunctionC", "ClosureC", "MapC", "NoFunctionF",
		"NilF", "RuntimeF", "ZeroF", "RelayedRuntimeF", "ReplacedF", "ClearedF", "BothF", "ElementF")
}
