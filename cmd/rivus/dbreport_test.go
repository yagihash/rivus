package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
)

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// sameAsReport compares what the file gives back with the report of the run it was written from.
func sameAsReport(t *testing.T, rep *report.Report, got *graphdb.Findings) {
	t.Helper()
	if len(got.Findings) != len(rep.Findings) {
		t.Fatalf("the file has %d findings, the report %d", len(got.Findings), len(rep.Findings))
	}
	for i, f := range rep.Findings {
		g := got.Findings[i]
		if g.ID != f.ID || g.Source.ID != f.Source.ID || g.Sink.ID != f.Sink.ID {
			t.Errorf("finding %d: %s %s %s in the file, %s %s %s in the report", i, g.ID, g.Source.ID, g.Sink.ID, f.ID, f.Source.ID, f.Sink.ID)
		}
		if w, h := asJSON(t, f), asJSON(t, g); w != h {
			t.Errorf("finding %s differs:\nreport: %s\nfile:   %s", f.ID, w, h)
		}
	}
	if len(got.Uncertainties) != len(rep.Uncertainties) {
		t.Fatalf("the file has %d uncertainties of its own, the report %d", len(got.Uncertainties), len(rep.Uncertainties))
	}
	for i, u := range rep.Uncertainties {
		if w, h := asJSON(t, u), asJSON(t, got.Uncertainties[i]); w != h {
			t.Errorf("uncertainty %d differs:\nreport: %s\nfile:   %s", i, w, h)
		}
	}
	inc, reasons := rep.IncompleteState()
	if got.Run.Incomplete != inc || !slices.Equal(got.Run.IncompleteReasons, reasons) {
		t.Errorf("incomplete: %v %v in the file, %v %v in the report", got.Run.Incomplete, got.Run.IncompleteReasons, inc, reasons)
	}
	if asJSON(t, got.Run.Target) != asJSON(t, rep.Target) {
		t.Errorf("target: %s in the file, %s in the report", asJSON(t, got.Run.Target), asJSON(t, rep.Target))
	}
	if asJSON(t, got.Run.Stats) != asJSON(t, rep.Stats) {
		t.Errorf("stats differ:\nreport: %s\nfile:   %s", asJSON(t, rep.Stats), asJSON(t, got.Run.Stats))
	}
}
