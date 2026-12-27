package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A row of a model file hits the same operand when its method is called directly and through a trait: a sink, an
// argument that a source fills and a check, as a flow does.
func TestRustSelfFirstRowsThroughATrait(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-self-trait"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(t.TempDir(), "self.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(binary, append([]string{"analyze"}, heavyLimits("-no-builtin-rules", "-ir", irFile,
		"-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))...)...)
	cmd.Stdin = noInput()
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range rep.Findings {
		// the case is where the sink function is called, or, for a row of the sinks on a method, where the source is
		at := f.Sink.Func
		if f.Sink.Symbol != "rust_self_trait::sink" {
			at = f.Source.Func
		}
		got = append(got, at[strings.LastIndex(at, "::")+2:])
	}
	slices.Sort(got)
	got = slices.Compact(got)
	want := []string{
		"write_direct_self", "extend_direct_arg", "from_direct_arg", "add_direct_self",
		"fill_direct_arg", "exact_direct_self",
		"cmp_direct_self", "max_direct_arg", "clamp_direct_self", "clamp_direct_last",
		"write_generic_self", "write_dyn_self", "extend_generic_arg", "from_generic_arg", "add_generic_self",
		"fill_generic_arg", "fill_dyn_arg", "exact_generic_self", "exact_dyn_self",
		"cmp_generic_self", "cmp_dyn_self", "max_generic_arg", "clamp_generic_self", "clamp_generic_last",
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("cases that reach a sink:\n got %v\nwant %v", got, want)
	}
}
