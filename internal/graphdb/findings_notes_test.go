package graphdb

import (
	"encoding/json"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A note about code of a dependency comes back with its mark from every place a note can be in, and a note without the mark comes
// back without it.
func TestNoteDependencyRoundTrip(t *testing.T) {
	notes := func() []*taint.Uncertainty {
		return []*taint.Uncertainty{
			{Kind: taint.KindDepthLimit, AttributableTo: taint.AttributableRivus, Func: "dep.F", Dependency: true},
			{Kind: taint.KindDepthLimit, AttributableTo: taint.AttributableRivus, Func: "app.F"},
		}
	}
	f := plainFinding("f1")
	f.Uncertainties, f.ReferenceNotes = notes(), notes()
	f.Paths = []taint.Path{taint.NewPath([]taint.Step{{Notes: notes(), ReferenceNotes: notes()}}, 0)}
	path := robustFile(t)
	if err := WriteFindings(path, &Findings{Findings: []*taint.Finding{f}, Uncertainties: notes(), Run: Run{IncompleteReasons: []string{}}}); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got, err := d.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Findings) != 1 {
		t.Fatalf("findings: %d", len(got.Findings))
	}
	step := got.Findings[0].Paths[0].StepList()[0]
	for place, us := range map[string][]*taint.Uncertainty{
		"report":            got.Uncertainties,
		"finding":           got.Findings[0].Uncertainties,
		"finding_reference": got.Findings[0].ReferenceNotes,
		"step":              step.Notes,
		"step_reference":    step.ReferenceNotes,
	} {
		g, _ := json.Marshal(us)
		w, _ := json.Marshal(notes())
		if string(g) != string(w) {
			t.Errorf("%s: got %s, want %s", place, g, w)
		}
	}
}
