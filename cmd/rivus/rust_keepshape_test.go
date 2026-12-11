package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A flow of a model that keeps the shape of an element (keep_shape: Index::index) is still the model's step: a finding that went
// through it says which model, as it does for a flow that collects (the elements of the fixtures that come through the copy).
func TestRustKeepShapeKeepsModelOnFinding(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-flow"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(t.TempDir(), "ir.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"analyze"}, heavyLimits("-sites", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-numeric-taint")...)
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err = notFailedIf(err, curatedAllowUnconverged); err != nil {
		t.Fatal(err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range rep.Findings {
		for _, m := range f.Models {
			if m.Symbol == "std::ops::Index::index" {
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no finding of testdata/rust-flow names std::ops::Index::index among its models")
	}
}
