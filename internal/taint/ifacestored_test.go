package taint

import (
	"slices"
	"testing"
)

// A write through an interface stored in a field reaches what is behind it, and no other object; a field that is only given
// from outside is noted instead (testdata/go/cases/ifacestored).
func TestWriteThroughAnInterfaceStoredInAField(t *testing.T) {
	checkCase(t, "ifacestored")
	res, _ := runCase(t, "ifacestored")
	if !slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool {
		return u.Detail == paramFieldDetail && u.Func == "(*example.com/cases/cases/ifacestored.view).put"
	}) {
		t.Error("no note at the write through the field that is only given from outside")
	}
}
