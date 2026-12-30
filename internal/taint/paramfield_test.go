package taint

import (
	"slices"
	"strings"
	"testing"
)

// A write through an interface held in a field of a parameter is noted at the call that writes
// (testdata/go/cases/paramfield), and nowhere that the write is followed or nothing is written.
func TestAWriteThroughAnInterfaceFieldOfAParameterIsNoted(t *testing.T) {
	checkCase(t, "paramfield")
	res, _ := runCase(t, "paramfield")
	var noted []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && u.Detail == paramFieldDetail {
			noted = append(noted, strings.ReplaceAll(u.Func, "example.com/cases/cases/paramfield.", ""))
		}
	}
	slices.Sort(noted)
	want := []string{"(*holdB).do", "(*holdC).do", "(*holdE).do", "(*holdF).do", "(*holdG).do", "(*outerD).do", "doA"}
	if !slices.Equal(noted, want) {
		t.Errorf("notes in %v, want %v", noted, want)
	}
}
