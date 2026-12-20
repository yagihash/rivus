package taint

import (
	"strings"
	"testing"
	"time"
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

// A reader of a cell of an object that the function keeps to itself (ctorreader's newPair: it returns another object) is not
// said: nobody else can fill that cell.
func TestUnfilledReadOfAnObjectKeptHereIsNotSaid(t *testing.T) {
	res, _ := runCase(t, "ctorreader")
	for _, u := range res.Uncertainties {
		if u.Kind == KindConcurrency && strings.Contains(u.Detail, "holds nothing yet") && strings.HasSuffix(u.Func, ".drain") {
			t.Errorf("a note on the reader of an object that is kept in the function: %s:%d", u.Position.File, u.Position.Line)
		}
	}
}

// A reader of a cell of an object that the function made and handed out through something the result element does not name (a
// field of the result, a parameter, a global) is said: whoever reaches that cell afterwards can fill it, and the summary does
// not carry the sink back to them. The object that nobody else reaches is not said (unfilledreader's keep).
func TestUnfilledReadIsSaidWhereTheObjectIsHandedOut(t *testing.T) {
	res, _ := runCase(t, "unfilledreader")
	said := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindConcurrency && strings.Contains(u.Detail, "holds nothing yet") {
			said[u.Func] = true
		}
	}
	const pkg = "(*example.com/cases/cases/unfilledreader."
	for _, form := range []string{"viaResult", "viaArg", "viaGlobal"} {
		if !said[pkg+form+").run"] {
			t.Errorf("no note on the reader of the object handed out by %s", form)
		}
	}
	if said[pkg+"kept).run"] {
		t.Error("a note on the reader of an object that nobody else reaches")
	}
}

// The second analysis of a constructor with its results seeded (resultseed.go) that the clock stops leaves out its result for
// the first one's, and the stop is said, as the stop of the first analysis is: func_timeouts in the stats, load_dependent, and an
// uncertainty for the function. A quiet clock says none.
func TestClockStopOfAResultSeedAnalysisIsCounted(t *testing.T) {
	count := func(r *Result) (n int) {
		for _, u := range r.Uncertainties {
			if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "func_timeout:") {
				n++
			}
		}
		return n
	}
	quiet, _ := runCase(t, "ctorreader")
	if quiet.Stats.FuncTimeouts != 0 || quiet.Stats.LoadDependent || count(quiet) != 0 {
		t.Fatalf("a quiet run says a clock stop: %+v", quiet.Stats)
	}
	secondAnalysisTimeout.Store(int64(time.Nanosecond))
	defer secondAnalysisTimeout.Store(0)
	r, _ := runCase(t, "ctorreader")
	if r.Stats.FuncTimeouts == 0 || !r.Stats.LoadDependent {
		t.Fatalf("func_timeouts=%d load_dependent=%v: the result-seed analysis did not stop on the clock", r.Stats.FuncTimeouts, r.Stats.LoadDependent)
	}
	if n := count(r); n != r.Stats.FuncTimeouts {
		t.Errorf("%d func_timeout uncertainties, stats count %d", n, r.Stats.FuncTimeouts)
	}
}
