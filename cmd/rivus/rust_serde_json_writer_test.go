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

// The model of serde_json::to_writer (arg1 -> arg0: what is serialised goes into the writer) carries a value to a sink that reads the writer.
// The zoo has no registry and so no serde_json (rust-misc.dead-allow), and the program of testdata/ir/rust_serde_json_writer.jsonl is what
// the extractor writes for such a call: the flow is found with the model, and not when the call is to a function that no model names.
func TestSerdeJSONToWriterCarriesTheValueIntoTheWriter(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, symbol string
		want         int
	}{{"to_writer", "serde_json::to_writer", 1}, {"a function with no model", "serde_json::to_nothing", 0}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile("../../testdata/ir/rust_serde_json_writer.jsonl")
			if err != nil {
				t.Fatal(err)
			}
			ir := filepath.Join(t.TempDir(), "p.jsonl")
			write(t, ir, strings.ReplaceAll(string(src), "serde_json::to_writer", c.symbol))
			out, err := exec.Command(binary, "analyze", "-ir", ir, "-rules", "../../testdata/ir/rust_serde_json_writer_rules.yaml", "-rules", "../../testdata/ir/rust_serde_json_writer_rules.rules.yaml", "-no-project-rules").Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
					t.Fatalf("analyze: %v", err)
				}
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != c.want {
				t.Errorf("findings = %d, want %d", len(rep.Findings), c.want)
			}
		})
	}
}
