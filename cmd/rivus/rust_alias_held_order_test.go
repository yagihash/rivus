package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// aliasHeld walks a map of cells; its result must be in a fixed order, or the reason that a read keeps (and so the path steps and the
// notes of a finding) changes from run to run (testdata/rust-flow: mutex::clone_alias, rc_field_alias).
// Without the sort of aliasHeld the output differs within the first few runs, so 12 runs are enough to catch a lost sort.
func TestRustAliasHeldOutputIsStable(t *testing.T) {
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
	var first []byte
	for i := 0; i < 12; i++ {
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err = notFailedIf(err, curatedAllowUnconverged); err != nil {
			t.Fatal(err)
		}
		var rep map[string]json.RawMessage
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal([]json.RawMessage{rep["findings"], rep["uncertainties"]})
		if first == nil {
			first = got
		} else if string(got) != string(first) {
			t.Fatalf("run %d wrote findings or uncertainties that differ from the first run", i+1)
		}
	}
}
