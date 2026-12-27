package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-errors-as: when the error that goes into errors.As is of the target's type, it is stored with its shape, so a method
// that reads the tainted field is a finding (ReadsTainted) and one that reads only the clean field is not (ReadsClean). A wrapper
// that errors.As looks through (ThroughWrapper) carries the whole argument, so what it stores is still a finding.
func TestErrorsAsKeepsTheShapeOfTheError(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-errors-as")
	args := []string{"analyze", "-db", filepath.Join(t.TempDir(), "g.db"), "-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "."}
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
	var got []int
	for _, f := range res.Findings {
		got = append(got, f.Sink.Position.Line)
	}
	sort.Ints(got)
	if !slices.Equal(got, []int{36, 54}) {
		t.Errorf("findings at errs.go lines %v, want [36 54] (ReadsTainted, ThroughWrapper; not ReadsClean at 45)", got)
	}
}
