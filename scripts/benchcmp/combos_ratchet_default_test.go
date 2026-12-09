package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// combosDefaultJSON is a combos.json of the default flags (benchcmp combos -default-flags -calls=false): go has rows of type string in two contexts,
// dart has none, rust has no ground truth.
const combosDefaultJSON = `{"rivus_flags":["-no-builtin-sources-sinks"],"languages":["dart","go"],"no_truth":["rust"],
"flow":{"dart":{"rows":0,"total":{},"contexts":{}},"go":{"rows":6,"total":{},"contexts":{"call":{"rows":4,"classes":{"silent_miss":1,"match":2,"match_caveat":1}},"pkg":{"rows":2,"classes":{"match":2}}}}},
"calls":null,"out_of_scope":{"go":5,"dart":3}}`

// The side of the default flags: -update writes flow_default and keeps the side of -numeric-taint; the check reads that side only, and judges it as the
// flow rows; a language with no row of type string passes while the baseline has none of it.
func TestCombosRatchetDefaultFlags(t *testing.T) {
	dir := t.TempDir()
	counts := filepath.Join(dir, "combos.json")
	numeric := filepath.Join(dir, "numeric.json")
	if err := os.WriteFile(counts, []byte(combosDefaultJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(numeric, []byte(combosJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	baseline := filepath.Join(dir, "combos-baseline.json")
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := combosRatchetMain(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	if code, out := run("-counts", numeric, "-baseline", baseline, "-update"); code != 0 {
		t.Fatalf("-update: %d %s", code, out)
	}
	if code, out := run("-default-flags", "-counts", counts, "-baseline", baseline, "-update"); code != 0 {
		t.Fatalf("-default-flags -update: %d %s", code, out)
	}
	written, err := os.ReadFile(baseline)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "go": {
    "extra": 2,
    "contexts": {
      "call": {
        "flow": {
          "silent_miss": 1,
          "false_positive": 0,
          "match": 1,
          "match_caveat": 1,
          "control_ok": 0
        },
        "calls": {
          "silent_miss": 1,
          "implicit_no_edge": 0,
          "edge": 3,
          "implicit_edge": 0,
          "static_silent_miss": 0,
          "static_edge": 0
        },
        "flow_default": {
          "silent_miss": 1,
          "false_positive": 0,
          "match": 2,
          "match_caveat": 1,
          "control_ok": 0
        }
      },
      "pkg": {
        "flow": {
          "silent_miss": 0,
          "false_positive": 0,
          "match": 2,
          "match_caveat": 0,
          "control_ok": 5
        },
        "flow_default": {
          "silent_miss": 0,
          "false_positive": 0,
          "match": 2,
          "match_caveat": 0,
          "control_ok": 0
        }
      }
    }
  }
}
`
	if string(written) != want {
		t.Errorf("-update wrote\n%s\nwant\n%s", written, want)
	}
	// the measurement of -numeric-taint rewrites its side only: flow_default stays
	if code, out := run("-counts", numeric, "-baseline", baseline, "-update"); code != 0 {
		t.Fatalf("-update again: %d %s", code, out)
	}
	if again, _ := os.ReadFile(baseline); string(again) != want {
		t.Errorf("-update of -numeric-taint changed flow_default:\n%s", again)
	}
	code, out := run("-default-flags", "-counts", counts, "-baseline", baseline, "-langs", "go,dart,rust")
	if code != 0 || !strings.Contains(out, "go: 2 contexts, 6 flow rows of type string") || !strings.Contains(out, "dart: no row of type string") ||
		!strings.Contains(out, "rust: no ground truth") || !strings.Contains(out, "the default flags") {
		t.Errorf("the same counts: %d %s", code, out)
	}
	if code, out := run("-counts", numeric, "-baseline", baseline, "-langs", "go"); code != 0 {
		t.Errorf("the side of -numeric-taint with flow_default in the baseline: %d %s", code, out)
	}
	// a worse count of the default flags fails, named by its side
	worse := filepath.Join(dir, "worse.json")
	if err := os.WriteFile(worse, bytes.Replace(written, []byte("\"match\": 2,\n          \"match_caveat\": 1,\n          \"control_ok\": 0\n        }\n      },"), []byte("\"match\": 3,\n          \"match_caveat\": 1,\n          \"control_ok\": 0\n        }\n      },"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := run("-default-flags", "-counts", counts, "-baseline", worse, "-langs", "go"); code != 1 || !strings.Contains(out, "go/call flow_default: match 3 -> 2 (worse)") {
		t.Errorf("worse: %d %s", code, out)
	}
	// the check against the base reads flow_default too
	if code, out := run("-base", worse, "-baseline", baseline); code != 1 || !strings.Contains(out, "go/call flow_default: match 3 -> 2 (worse)") {
		t.Errorf("-base worse: %d %s", code, out)
	}
	// a measurement of the other flags is refused
	if code, out := run("-default-flags", "-counts", numeric, "-baseline", baseline); code != 1 || !strings.Contains(out, "has calls") {
		t.Errorf("-default-flags with a measurement of -numeric-taint: %d %s", code, out)
	}
	if code, out := run("-counts", counts, "-baseline", baseline); code != 1 || !strings.Contains(out, "no calls") {
		t.Errorf("a measurement of the default flags without -default-flags: %d %s", code, out)
	}
	if code, _ := run("-default-flags", "-base", baseline); code != 2 {
		t.Errorf("-default-flags -base: %d, want 2", code)
	}
}

// A language whose rows of type string are in the baseline but were not measured fails; a language with no row of type string that is not in it passes.
func TestCheckCombosRatchetDefaultLangs(t *testing.T) {
	side := &ProgFlowBaseline{Baseline: Baseline{Match: 2}}
	base := CombosRatchetFile{
		"go":   {Contexts: map[string]ComboContextBaseline{"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 1}}, FlowDefault: side}}},
		"dart": {Contexts: map[string]ComboContextBaseline{"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 1}}}}},
	}
	now := comboMeasured{File: CombosRatchetFile{"go": {Contexts: map[string]ComboContextBaseline{"call": {FlowDefault: &ProgFlowBaseline{Baseline: Baseline{Match: 2}}}}}}, Default: true, NoRows: []string{"dart"}}
	if got := CheckCombosRatchet(base, now, []string{"go", "dart"}); len(got) != 0 {
		t.Errorf("the same counts: %v", got)
	}
	gone := comboMeasured{File: CombosRatchetFile{}, Default: true, NoRows: []string{"go"}}
	if got := strings.Join(CheckCombosRatchet(base, gone, []string{"go"}), "\n"); !strings.Contains(got, "go/call flow_default: it is in the baseline, but it was not measured") {
		t.Errorf("go without rows of type string: %q", got)
	}
	if got := CheckCombosRatchet(base, comboMeasured{File: CombosRatchetFile{}, Default: true}, []string{"dart"}); len(got) == 0 {
		t.Error("-langs dart, neither measured nor without rows, passed")
	}
	// -update of a measurement where go has no row of type string removes its side, and keeps the other one
	merged := cloneCombos(t, base)
	mergeComboUpdate(merged, gone)
	if c := merged["go"].Contexts["call"]; c.FlowDefault != nil || c.Flow == nil {
		t.Errorf("after -update without rows of go: %+v", c)
	}
}
