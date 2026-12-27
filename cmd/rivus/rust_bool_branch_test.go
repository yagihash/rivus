package main

import (
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// Rust's MIR switches on a bool with `switchInt(c)`, which the extractor writes as `c == 0` against an int constant. A caller that
// passes the bool `false` must make the guard on `c` decide: `pick_int(false, source(), 20)` returns the 20, so its sink has no
// flow, and `pick_int(true, ...)` still has one. The IR is what the Rust extractor writes for that crate
// (testdata/ir/rust_bool_branch.jsonl), so that this runs without the Rust toolchain.
func TestRustBoolParamGuardDecidesAtTheCall(t *testing.T) {
	t.Parallel()
	out, err := exec.Command(binary, "analyze", "-ir", "../../testdata/ir/rust_bool_branch.jsonl", "-rules", "../../testdata/ir/rust_bool_branch_rules.yaml", "-rules", "../../testdata/ir/rust_bool_branch_rules.rules.yaml", "-numeric-taint").Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Sink.Func)
	}
	if len(got) != 1 || got[0] != "rust_numeric::flow_int" {
		t.Errorf("want only the flow of flow_int, got %v", got)
	}
}
