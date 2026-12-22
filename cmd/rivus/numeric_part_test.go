package main

import "testing"

// A flow to a named part of a numeric result writes below it: the input still stops at the number, and is counted so.
func TestNumericStopWithFlowToPartOfResult(t *testing.T) {
	t.Parallel()
	rep, _ := runCut(t, "\nfunc Size(s string) int { return len(s) }\nfunc Count(int) {}\n", `
propagators:
  - symbol: example.com/tmp/lib.Size
    flows: [{from: arg0, to: result.value}]
    origin: human
`, `package main

import "example.com/tmp/lib"

func F() {
	lib.Count(lib.Size(lib.Source()))
}
`)
	if stops := rep.Summary.NumericStops; stops.Total == 0 {
		t.Errorf("numeric_stops = %+v, want the stop at Size", stops)
	}
}
