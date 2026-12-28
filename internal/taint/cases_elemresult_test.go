package taint

import "testing"

// An element that a function of slices hands out is the object of the slice: its fields are the ones a caller filled.
func TestElementResultsHaveTheFieldsOfTheElements(t *testing.T) {
	checkCase(t, "elemresult")
}
