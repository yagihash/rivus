package taint

import "testing"

// A read of a field that was overwritten does not see what the struct held there when it was stored whole, and each way to
// break that keeps its flow (testdata/go/cases/valuestrong).
func TestValueStrongStore(t *testing.T) { checkCase(t, "valuestrong") }

// A read through a pointer held in the cell, and a read of another language, take an element where it is held.
func TestPlaceRead(t *testing.T) {
	for _, c := range []struct {
		src, cell string
		isGo      bool
		want      string
	}{
		{"/Author", "", true, "/Author"},
		{"/In/X", "/In", true, "/In/X"},
		{"/In", "/In/X", true, "/In/X"},        // held below what is read
		{"/Other", "/Author", true, "/Author"}, // not above it
		{"/Ptr/*/X", "", true, ""},
		{"/Author", "", false, ""},
	} {
		if got := placeRead(c.src, c.cell, c.isGo); got != c.want {
			t.Errorf("placeRead(%q, %q, %v) = %q, want %q", c.src, c.cell, c.isGo, got, c.want)
		}
	}
}
