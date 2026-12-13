package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// A closure whose callee is not known (a function pointer, a `dyn Fn`) that is given to `thread::spawn`, and whose `join` result
// reaches a sink (testdata/rust-flow/src/thread.rs, spawn_unknown_*): the flow is neither dropped silently nor told as clear.
// The finding is on the sink with requires_review, and the call carries the uncertainty that says why.
func TestRustThreadSpawnUnknownCallee(t *testing.T) {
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
	args := heavyLimits("-sites", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-numeric-taint")
	cmd := exec.Command(binary, append([]string{"analyze"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}

	const file = "src/thread.rs"
	// the source line, the sink line and the call that carries the uncertainty
	for _, c := range []struct {
		name               string
		source, sink, call int
		kind               string
	}{
		{"captured by the closure (fn pointer)", 36, 39, 37, taint.KindUnresolvedCallee},
		// the box is followed to the closure that was put in it, so the call is a dispatch with one candidate, not an unmodelled call
		{"given as an argument (Box<dyn Fn>)", 50, 45, 43, taint.KindDynamicDispatch},
	} {
		var found *taint.Finding
		for _, fd := range rep.Findings {
			if fd.Source.Position.File == file && fd.Source.Position.Line == c.source && fd.Sink.Position.File == file && fd.Sink.Position.Line == c.sink {
				found = fd
			}
		}
		if found == nil {
			t.Errorf("%s: silently dropped: no finding from %s:%d to %s:%d", c.name, file, c.source, file, c.sink)
			continue
		}
		if found.Confidence == taint.ConfidenceClear {
			t.Errorf("%s: the finding is clear, with a callee that is not known", c.name)
		}
		has := false
		for _, u := range found.Uncertainties {
			if u.Kind == c.kind && u.Position.File == file && u.Position.Line == c.call {
				has = true
			}
		}
		if !has {
			t.Errorf("%s: no %s at %s:%d on the finding, got %+v", c.name, c.kind, file, c.call, found.Uncertainties)
		}
	}
}
