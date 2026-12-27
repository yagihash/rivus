package main

import "testing"

// A flow to a named part of a numeric result writes below it: the input still stops at the number, and is counted so.
func TestNumericStopWithFlowToPartOfResult(t *testing.T) {
	t.Parallel()
	rep := runCutRows(t, "\nfunc Size(s string) int { return len(s) }\nfunc Count(int) {}\n", `- function: example.com/tmp/lib.Size
  moves: [{from: arg0, to: result.value}]
bodies:
  reason: the row stands for the body
  replaced_by_rows: [{function: example.com/tmp/lib.Size}]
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
