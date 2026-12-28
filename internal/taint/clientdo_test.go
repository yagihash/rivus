package taint

import (
	"slices"
	"testing"
)

// The row of (*http.Client).Do moves the URL and the method of the request to the error, and no other field
// (testdata/go/cases/clientdo).
func TestClientDoError(t *testing.T) { checkCase(t, "clientdo") }

// A program that names no field of the request: the shipped row still reads the fields it names, with no note.
func TestClientDoErrorFieldsNotNamedByTheProgram(t *testing.T) {
	checkCase(t, "clientdounnamed")
	res, _ := runCase(t, "clientdounnamed")
	if slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindFieldUnresolved }) {
		t.Errorf("a shipped row noted a field as unresolved")
	}
}
