package main

import (
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The message of a failed assert, read in a handler (`on AssertionError catch (e) { x = e.message as int; }`), is a flow with no
// access_path_truncated: the second copy of the thrown value in OpExceptionValue does not extend what a parameter that was thrown
// as it is holds by "/*" again and again (a path that grows by a step in each pass reaches the depth limit whatever it is). The IR
// is what the Dart extractor writes for a library of one function that asserts with its parameter and one that calls it with the
// source (testdata/ir/dart_assert_catch.jsonl), so that this runs without the Dart SDK.
func TestAssertMessageFlowHasNoPathCut(t *testing.T) {
	t.Parallel()
	out, err := exec.Command(binary, "analyze", "-ir", "../../testdata/ir/dart_assert_catch.jsonl", "-rules", "../../testdata/ir/dart_assert_catch_rules.yaml", "-rules", "../../testdata/ir/dart_assert_catch_rules.rules.yaml", "-numeric-taint").Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 1 {
		t.Fatalf("want the one flow from the source to the sink, got %d findings", len(rep.Findings))
	}
	for _, u := range rep.Findings[0].Uncertainties {
		t.Errorf("an uncertainty on the flow: %s (%s)", u.Kind, u.Detail)
	}
}
