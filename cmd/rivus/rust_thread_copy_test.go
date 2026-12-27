package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A closure that `thread::spawn` runs has no note of the thread where the sink reads a number, a string or a bool that `move` put in
// its environment (a copy: copiedFreeVar); what it shares with the parent (an Arc, a Mutex, a channel, a struct, a box, a collection)
// keeps the note. testdata/rust-thread-copy names the cases: the sink of `copy_*` has no note, the one of `keep_*` has it.
func TestRustThreadCopyNote(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-thread-copy"))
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
	args := append([]string{"analyze"}, heavyLimits("-sites", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"), "-numeric-taint")...)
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
	note := map[string]bool{}
	for _, f := range rep.Findings {
		name := strings.TrimPrefix(f.Sink.Func, "rust_thread_copy::cases::")
		if i := strings.Index(name, "::"); i >= 0 {
			name = name[:i]
		}
		for _, u := range f.ReferenceNotes { // concurrency is a reference note
			if u.Kind == "concurrency" {
				note[name] = true
			}
		}
		switch {
		case strings.HasPrefix(name, "copy_") || name == "helper":
			if note[name] {
				t.Errorf("%s: a copy that the thread owns still has the note of the thread", name)
			}
		case strings.HasPrefix(name, "keep_"):
			if !note[name] {
				t.Errorf("%s: what is shared with the parent has lost the note of the thread", name)
			}
		}
	}
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		name := strings.TrimPrefix(f.Sink.Func, "rust_thread_copy::cases::")
		seen[name[:strings.Index(name+"::", "::")]] = true
	}
	for _, n := range []string{"copy_number", "copy_string", "copy_bool", "helper", "copy_two_captures", "keep_arc_mutex", "keep_struct", "keep_box", "keep_channel", "keep_vec"} {
		if !seen[n] {
			t.Errorf("%s: no finding", n)
		}
	}
}
