package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// hash/crc32.Checksum has a numeric_flows row: the checksum is a number computed from the data. A number is not followed by
// default (numeric_stop, no finding), and with -numeric-taint the row carries the data's taint into it, so the sink is reached.
func TestStdNumericFlowsCrc32Checksum(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-models")
	count := func(extra ...string) int {
		args := append([]string{"analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "lab.yaml", "-workers", "2", "-detail", "summary"}, extra...)
		out := runIn(t, binary, dir, nil, append(args, "./hash-crc32/...")...)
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
		t.Errorf("-numeric-taint: %d findings, want 1 (the checksum carries the data's taint)", n)
	}
}
