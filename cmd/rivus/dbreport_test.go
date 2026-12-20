package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// notInTheFile are the parts of a finding that the taint layer of the file does not hold yet (left out of both sides of the comparison).
var notInTheFile = struct {
	finding []string // keys of a finding
	step    []string // keys of a step
}{
	finding: []string{"source", "sink", "other_sources", "uncertainties", "reference_notes", "models", "conditional_nodes", "shared_state"},
	step:    []string{"snippet", "notes", "reference_notes", "model", "flat"},
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// held is a finding as JSON without what the file does not hold yet, and without the byte offsets that its positions do not keep.
func held(t *testing.T, f *taint.Finding) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(asJSON(t, f)), &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range notInTheFile.finding {
		delete(m, k)
	}
	paths, _ := m["paths"].([]any)
	for _, p := range paths {
		steps, _ := p.(map[string]any)["steps"].([]any)
		for _, s := range steps {
			sm := s.(map[string]any)
			for _, k := range notInTheFile.step {
				delete(sm, k)
			}
			delete(sm["position"].(map[string]any), "offset")
		}
	}
	b, _ := json.Marshal(m)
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
		if w, h := held(t, f), held(t, g); w != h {
			t.Errorf("finding %s differs:\nreport: %s\nfile:   %s", f.ID, w, h)
		}
	}
	if len(got.Uncertainties) != len(rep.Uncertainties) {
		t.Fatalf("the file has %d uncertainties of its own, the report %d", len(got.Uncertainties), len(rep.Uncertainties))
	}
	for i, u := range rep.Uncertainties {
		g := got.Uncertainties[i]
		if g.Kind != u.Kind || g.Func != u.Func || g.Detail != u.Detail || g.Position.File != u.Position.File || g.Position.Line != u.Position.Line || g.Position.Column != u.Position.Column {
			t.Errorf("uncertainty %d: %+v in the file, %+v in the report", i, g, u)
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
