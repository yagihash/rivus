package taint

import (
	"encoding/json"
	"testing"
)

// The steps that a path makes when it is written are the ones the finding was built on (path_steps, Len), also for the cases
// whose notes of the order are decided (seqorder), and the same at every call.
func TestPathStepListMatchesWhatTheFindingWasBuiltOn(t *testing.T) {
	for _, name := range []string{"seqorder", "nomodelcb"} {
		res, _ := runCase(t, name)
		if len(res.Findings) == 0 {
			t.Fatalf("%s: no findings", name)
		}
		for _, f := range res.Findings {
			for i := range f.Paths {
				p := &f.Paths[i]
				if got := len(p.StepList()); got != p.Len() || got != f.PathSteps {
					t.Errorf("%s %s: %d steps made, Len %d, path_steps %d", name, f.ID, got, p.Len(), f.PathSteps)
				}
				a, _ := json.Marshal(p)
				b, _ := json.Marshal(p)
				if string(a) != string(b) {
					t.Errorf("%s %s: the JSON of the path is not the same twice", name, f.ID)
				}
			}
		}
	}
}
