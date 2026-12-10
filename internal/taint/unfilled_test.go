package taint

import (
	"strings"
	"testing"
)

// A reader that a constructor starts on a cell of the object it builds (testdata/go/cases/ctorreader): the sink is in the reader,
// and what fills the cell is put there by the caller of the constructor. The summary of the constructor carries the sink read of
// its result (resultseed.go), so the flow of the caller is found, and the note that says an unfilled read (unfilled.go) is gone
// where the summary carries it.
func TestResultSinkCarriesTheFillOfTheCaller(t *testing.T) {
	res, _ := runCase(t, "ctorreader")
	from := map[string]bool{}
	for _, f := range res.Findings {
		for _, fn := range []string{"Fed", "Own", "Idle"} {
			if strings.HasSuffix(f.Source.Func, "."+fn) {
				from[fn] = true
			}
		}
	}
	if !from["Fed"] {
		t.Error("no finding from Fed: the caller of the constructor fills the cell that the reader reads")
	}
	if !from["Own"] {
		t.Error("no finding from Own: the function fills the cell it reads itself")
	}
	if from["Idle"] {
		t.Error("a finding from Idle, which puts a constant")
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindConcurrency && strings.Contains(u.Detail, "holds nothing yet") && strings.HasSuffix(u.Func, ".run") {
			t.Errorf("the summary carries the sink, but it is said as unfilled: %s:%d", u.Position.File, u.Position.Line)
		}
	}
}

// A function that makes an object and hands it out leaves a read of a cell of it unfilled where nothing carries it: it is said.
// The reader here reads the channel of an object that the function keeps to itself while it returns another.
func TestUnfilledReadIsSaidWhereNothingCarriesIt(t *testing.T) {
	res, _ := runCase(t, "ctorreader")
	var said int
	for _, u := range res.Uncertainties {
		if u.Kind == KindConcurrency && strings.Contains(u.Detail, "holds nothing yet") {
			said++
			if !strings.HasSuffix(u.Func, ".drain") {
				t.Errorf("the note is not on the sink of the reader: %s", u.Func)
			}
		}
	}
	if said == 0 {
		t.Error("no note of an unfilled read")
	}
}
