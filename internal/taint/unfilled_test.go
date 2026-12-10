package taint

import (
	"strings"
	"testing"
)

// A reader that a constructor starts on a cell of the object it builds (testdata/go/cases/ctorreader): the sink is in the reader,
// and what fills the cell is put there by the caller of the constructor, which the summary of the constructor cannot say. The
// sink is said as concurrency, at its place, and nothing is said where the function fills the cell itself.
func TestUnfilledReadIsSaid(t *testing.T) {
	res, _ := runCase(t, "ctorreader")
	var sinkLine int
	for _, u := range res.Uncertainties {
		if u.Kind == KindConcurrency && strings.Contains(u.Detail, "holds nothing yet") {
			if sinkLine != 0 && sinkLine != u.Position.Line {
				t.Errorf("the note stands at two places: %d and %d", sinkLine, u.Position.Line)
			}
			sinkLine = u.Position.Line
			if !strings.HasSuffix(u.Func, ".run") || !strings.HasSuffix(u.Position.File, "ctorreader.go") {
				t.Errorf("the note is not on the sink of the reader: %s %s", u.Func, u.Position.File)
			}
		}
	}
	if sinkLine == 0 {
		t.Fatal("no note of an unfilled read")
	}
	for _, f := range res.Findings {
		if f.Sink.Position.Line != sinkLine {
			t.Errorf("a finding that is not of the sink of the reader: %+v", f.Sink.Position)
		}
		if strings.HasSuffix(f.Source.Func, ".Idle") {
			t.Errorf("a finding from Idle, which puts a constant: %+v", f.Source.Position)
		}
	}
}

// The flow that the function itself fills is found, whatever the order of the statements, and then the read is not unfilled.
func TestFilledReadIsFound(t *testing.T) {
	res, _ := runCase(t, "ctorreader")
	var own bool
	for _, f := range res.Findings {
		own = own || strings.HasSuffix(f.Source.Func, ".Own")
	}
	if !own {
		t.Error("no finding from Own: the function fills the cell it reads")
	}
}
