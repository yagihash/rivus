package main

import (
	"encoding/json"
	"os/exec"
	"testing"
)

// The summary says the peak memory of each phase, and the stats count the cells that the analyses built: both are only read.
func TestSummaryHasMemoryPhasesAndCellCounts(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	cmd := exec.Command(binary, "analyze", "-workers", "1", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Stdin = noInput()
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Summary struct {
			Peak   int64 `json:"memory_peak_bytes"`
			Phases []struct {
				Phase string `json:"phase"`
				Peak  int64  `json:"peak_bytes"`
			} `json:"memory_phases"`
		} `json:"summary"`
		Raw map[string]json.RawMessage `json:"stats"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Summary.Phases) == 0 || rep.Summary.Phases[len(rep.Summary.Phases)-1].Phase != "taint" {
		t.Fatalf("memory_phases = %+v", rep.Summary.Phases)
	}
	for _, p := range rep.Summary.Phases {
		if p.Peak <= 0 || p.Peak > rep.Summary.Peak {
			t.Errorf("phase %s: peak_bytes %d, memory_peak_bytes %d", p.Phase, p.Peak, rep.Summary.Peak)
		}
	}
	for _, k := range []string{"summary_elem_bytes_est", "cell_paths_total", "largest_cell_paths"} {
		var n int64
		if err := json.Unmarshal(rep.Raw[k], &n); err != nil || n <= 0 {
			t.Errorf("stats.%s = %s (%v)", k, rep.Raw[k], err)
		}
	}
}
