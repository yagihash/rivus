package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-errors-as: errors.As stores the error it found with the shape of the one that went in, so a method that reads the
// tainted field is a finding (ReadsTainted) and a method that reads only the clean field is not (ReadsClean).
func TestErrorsAsKeepsTheShapeOfTheError(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-errors-as")
	args := []string{"analyze", "-db", filepath.Join(t.TempDir(), "g.db"), "-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-rules", "rules.yaml", "."}
	var res struct {
		Findings []struct {
			Sink struct {
				Position struct{ Line int } `json:"position"`
			} `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(runIn(t, binary, dir, nil, args...), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("%d findings, want 1 (ReadsTainted only): %+v", len(res.Findings), res.Findings)
	}
	if l := res.Findings[0].Sink.Position.Line; l != 28 {
		t.Errorf("finding at errs.go:%d, want 28 (Run(e.Detail()) in ReadsTainted)", l)
	}
}
