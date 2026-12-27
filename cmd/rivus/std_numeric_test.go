package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A numeric_moves row carries the data's taint into a number computed from it (a checksum, a rounded number). A number
// is not followed by default (numeric_stop, no finding), and with -numeric-taint the row reaches the sink.
func TestStdNumericFlows(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-models")
	for _, target := range []string{"hash-crc32/Checksum", "math/Round"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			count := func(extra ...string) int {
				args := append([]string{"analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "lab.yaml", "-rules", "lab.rules.yaml", "-workers", "2", "-detail", "summary"}, extra...)
				out := runIn(t, binary, dir, nil, append(args, "./"+target+"/...")...)
				var res struct {
					Findings []json.RawMessage `json:"findings"`
				}
				if err := json.Unmarshal(out, &res); err != nil {
					t.Fatal(err)
				}
				return len(res.Findings)
			}
			if n := count(); n != 0 {
				t.Errorf("default flags: %d findings, want 0 (a number is not followed)", n)
			}
			if n := count("-numeric-taint"); n != 1 {
				t.Errorf("-numeric-taint: %d findings, want 1 (the number carries the data's taint)", n)
			}
		})
	}
}
