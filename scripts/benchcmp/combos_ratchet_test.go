package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// comboBase is a baseline of the combos: go with two contexts (call has both sides, pkg only the flow rows), dart with one.
func comboBase() CombosRatchetFile {
	return CombosRatchetFile{
		"go": {Extra: 3, Contexts: map[string]ComboContextBaseline{
			"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{SilentMiss: 2, FalsePositive: 1, Match: 10, MatchCaveat: 4}}, Calls: &ComboCallsBaseline{SilentMiss: 1, ImplicitNoEdge: 1, Edge: 20, ImplicitEdge: 5, StaticSilentMiss: 1, StaticEdge: 2}},
			"pkg":  {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 7}}},
		}},
		"dart": {Contexts: map[string]ComboContextBaseline{"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 3}}, Calls: &ComboCallsBaseline{Edge: 4}}}},
	}
}

// cloneCombos copies a file deeply, so that a test can move one count.
func cloneCombos(t *testing.T, f CombosRatchetFile) CombosRatchetFile {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ReadCombosBaseline(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func measured(f CombosRatchetFile, noTruth ...string) comboMeasured {
	return comboMeasured{File: f, NoTruth: noTruth}
}

func TestCheckCombosRatchet(t *testing.T) {
	base := comboBase()
	if got := CheckCombosRatchet(base, measured(cloneCombos(t, base)), nil); len(got) != 0 {
		t.Fatalf("the same counts: %v", got)
	}
	flow := func(f CombosRatchetFile) *ProgFlowBaseline { return f["go"].Contexts["call"].Flow }
	calls := func(f CombosRatchetFile) *ComboCallsBaseline { return f["go"].Contexts["call"].Calls }
	cases := []struct {
		name        string
		worse, bet  func(CombosRatchetFile)
		key, metric string
	}{
		{"flow silent_miss", func(f CombosRatchetFile) { flow(f).SilentMiss++ }, func(f CombosRatchetFile) { flow(f).SilentMiss-- }, "go/call flow", "silent_miss"},
		{"flow false_positive", func(f CombosRatchetFile) { flow(f).FalsePositive++ }, func(f CombosRatchetFile) { flow(f).FalsePositive-- }, "go/call flow", "false_positive"},
		{"flow match", func(f CombosRatchetFile) { flow(f).Match-- }, func(f CombosRatchetFile) { flow(f).Match++ }, "go/call flow", "match"},
		{"calls silent_miss", func(f CombosRatchetFile) { calls(f).SilentMiss++ }, func(f CombosRatchetFile) { calls(f).SilentMiss-- }, "go/call calls", "silent_miss"},
		{"calls implicit_no_edge", func(f CombosRatchetFile) { calls(f).ImplicitNoEdge++ }, func(f CombosRatchetFile) { calls(f).ImplicitNoEdge-- }, "go/call calls", "implicit_no_edge"},
		{"calls edge", func(f CombosRatchetFile) { calls(f).Edge-- }, func(f CombosRatchetFile) { calls(f).Edge++ }, "go/call calls", "edge"},
		{"calls implicit_edge", func(f CombosRatchetFile) { calls(f).ImplicitEdge-- }, func(f CombosRatchetFile) { calls(f).ImplicitEdge++ }, "go/call calls", "implicit_edge"},
		{"calls static_silent_miss", func(f CombosRatchetFile) { calls(f).StaticSilentMiss++ }, func(f CombosRatchetFile) { calls(f).StaticSilentMiss-- }, "go/call calls", "static_silent_miss"},
		{"calls static_edge", func(f CombosRatchetFile) { calls(f).StaticEdge-- }, func(f CombosRatchetFile) { calls(f).StaticEdge++ }, "go/call calls", "static_edge"},
		{"extra", func(f CombosRatchetFile) { g := f["go"]; g.Extra++; f["go"] = g }, func(f CombosRatchetFile) { g := f["go"]; g.Extra--; f["go"] = g }, "go calls", "extra"},
	}
	for _, c := range cases {
		now := cloneCombos(t, base)
		c.worse(now)
		got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n")
		if !strings.Contains(got, c.key+": "+c.metric) || !strings.Contains(got, "(worse)") || strings.Contains(got, "(better)") {
			t.Errorf("%s worse: %q", c.name, got)
		}
		// the baseline of this change against the one of the base: worse fails, better passes
		if bad := CheckCombosBaselineAgainstBase(base, now); len(bad) == 0 {
			t.Errorf("%s: a worse baseline passed against the base", c.name)
		}
		now = cloneCombos(t, base)
		c.bet(now)
		got = strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n")
		if !strings.Contains(got, c.key+": "+c.metric) || !strings.Contains(got, "(better)") || !strings.Contains(got, combosUpdateHint) {
			t.Errorf("%s better: %q", c.name, got)
		}
		if bad := CheckCombosBaselineAgainstBase(base, now); len(bad) != 0 {
			t.Errorf("%s: a better baseline failed against the base: %v", c.name, bad)
		}
	}
	// match_caveat has no worse side: either way fails, and the base check does not judge it
	for _, d := range []int{1, -1} {
		now := cloneCombos(t, base)
		flow(now).MatchCaveat += d
		got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n")
		if !strings.Contains(got, "go/call flow: match_caveat 4 -> ") || !strings.Contains(got, "(changed)") {
			t.Errorf("match_caveat %+d: %q", d, got)
		}
		if bad := CheckCombosBaselineAgainstBase(base, now); len(bad) != 0 {
			t.Errorf("match_caveat %+d against the base: %v", d, bad)
		}
	}
}

// A context (or a side of one) that is on one side only fails: a new context must be taken into the baseline, and a gone one must not pass silently.
func TestCheckCombosRatchetContexts(t *testing.T) {
	base := comboBase()
	now := cloneCombos(t, base)
	now["go"].Contexts["iface"] = ComboContextBaseline{Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 1}}}
	if got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n"); !strings.Contains(got, "go/iface flow: measured, but it is not in the baseline") {
		t.Errorf("a new context: %q", got)
	}
	now = cloneCombos(t, base)
	delete(now["go"].Contexts, "pkg")
	if got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n"); !strings.Contains(got, "go/pkg flow: it is in the baseline, but it was not measured") {
		t.Errorf("a gone context: %q", got)
	}
	if bad := strings.Join(CheckCombosBaselineAgainstBase(base, now), "\n"); !strings.Contains(bad, "go/pkg flow: it is in the baseline of the base, but it is gone") {
		t.Errorf("a gone context against the base: %q", bad)
	}
	now = cloneCombos(t, base)
	c := now["go"].Contexts["call"]
	c.Calls = nil
	now["go"].Contexts["call"] = c
	if got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n"); !strings.Contains(got, "go/call calls: it is in the baseline, but it was not measured") {
		t.Errorf("gone calls of a context: %q", got)
	}
}

// -langs: a job of one language reads the baseline for that language only. A language with no ground truth of the combos (no_truth) that is not in the
// baseline passes; one that is in the baseline fails; a language of -langs that is nowhere fails; a measured language that -langs does not name fails.
func TestCheckCombosRatchetLangs(t *testing.T) {
	base := comboBase()
	only := func(l string) CombosRatchetFile { return CombosRatchetFile{l: cloneCombos(t, base)[l]} }
	for _, l := range []string{"go", "dart"} {
		if got := CheckCombosRatchet(base, measured(only(l)), []string{l}); len(got) != 0 {
			t.Errorf("-langs %s: %v", l, got)
		}
	}
	if got := CheckCombosRatchet(base, measured(only("go")), nil); len(got) == 0 {
		t.Error("without -langs, dart not measured must fail")
	}
	if got := CheckCombosRatchet(base, measured(CombosRatchetFile{}, "rust"), []string{"rust"}); len(got) != 0 {
		t.Errorf("-langs rust, no ground truth: %v", got)
	}
	if got := CheckCombosRatchet(base, measured(CombosRatchetFile{}), []string{"rust"}); len(got) == 0 {
		t.Error("-langs rust, neither measured nor without a ground truth, passed")
	}
	if got := CheckCombosRatchet(base, measured(CombosRatchetFile{}, "go"), []string{"go"}); len(got) == 0 {
		t.Error("-langs go, in the baseline but without a ground truth, passed")
	}
	if got := CheckCombosRatchet(base, measured(cloneCombos(t, base)), []string{"go"}); len(got) == 0 {
		t.Error("-langs go with dart measured passed")
	}
}

func TestReadCombosBaselineStrict(t *testing.T) {
	for _, s := range []string{
		`{"go":{"extra":0,"contexts":{"call":{"flow":{"silent_miss":0,"uncertain_miss":1}}}}}`,
		`{"go":{"extra":0,"contexts":{"call":{"calls":{"edge":1,"extra":1}}}}}`,
		`{"go":{"extra":0,"lines":1,"contexts":{"call":{"flow":{"match":1}}}}}`,
		`{"go":{"extra":0,"contexts":{}}}`,
	} {
		if _, err := ReadCombosBaseline(strings.NewReader(s)); err == nil {
			t.Errorf("%s was read", s)
		}
	}
}

// combosJSON is a combos.json of benchcmp combos: go measured (two contexts), rust without a ground truth.
const combosJSON = `{"rivus_flags":["-numeric-taint"],"languages":["go"],"no_truth":["rust"],
"flow":{"go":{"rows":5,"total":{},"contexts":{"call":{"rows":3,"classes":{"silent_miss":1,"match":1,"match_caveat":1}},"pkg":{"rows":2,"classes":{"match":2,"control_ok":5}}}}},
"calls":{"go":{"total":{"lines":4,"edge":3,"silent_miss":1,"extra":2,"extra_unprobed":7},"contexts":{"call":{"lines":4,"edge":3,"silent_miss":1,"uncertain":9}}}},
"out_of_scope":{"go":0}}`

func TestCombosRatchetMain(t *testing.T) {
	dir := t.TempDir()
	counts := filepath.Join(dir, "combos.json")
	if err := os.WriteFile(counts, []byte(combosJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	baseline := filepath.Join(dir, "combos-baseline.json")
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := combosRatchetMain(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	if code, out := run("-counts", counts, "-baseline", baseline, "-update"); code != 0 {
		t.Fatalf("-update: %d %s", code, out)
	}
	written, err := os.ReadFile(baseline)
	if err != nil {
		t.Fatal(err)
	}
	// only the judged counts are written: no uncertain, extra_unprobed, lines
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
        }
      },
      "pkg": {
        "flow": {
          "silent_miss": 0,
          "false_positive": 0,
          "match": 2,
          "match_caveat": 0,
          "control_ok": 5
        }
      }
    }
  }
}
`
	if string(written) != want {
		t.Errorf("-update wrote\n%s\nwant\n%s", written, want)
	}
	code, out := run("-counts", counts, "-baseline", baseline, "-langs", "go,rust")
	if code != 0 || !strings.Contains(out, "go: 2 contexts, 5 flow rows, 4 calls lines") || !strings.Contains(out, "rust: no ground truth") {
		t.Errorf("the same counts: %d %s", code, out)
	}
	// a worse baseline (the one that was written, with a lower match) fails
	worse := filepath.Join(dir, "worse.json")
	if err := os.WriteFile(worse, bytes.Replace(written, []byte(`"match": 2`), []byte(`"match": 3`), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := run("-counts", counts, "-baseline", worse, "-langs", "go"); code != 1 || !strings.Contains(out, "go/pkg flow: match 3 -> 2 (worse)") {
		t.Errorf("worse: %d %s", code, out)
	}
	// -base: this change's baseline (written) against a base that had match 3: worse fails, and -warn makes it a warning
	if code, out := run("-base", worse, "-baseline", baseline); code != 1 || !strings.Contains(out, "go/pkg flow: match 3 -> 2 (worse)") {
		t.Errorf("-base worse: %d %s", code, out)
	}
	if code, out := run("-base", worse, "-baseline", baseline, "-warn"); code != 0 || !strings.Contains(out, "WARN") {
		t.Errorf("-base -warn: %d %s", code, out)
	}
	if code, out := run("-base", baseline, "-baseline", worse); code != 0 || !strings.Contains(out, "ok") {
		t.Errorf("-base better: %d %s", code, out)
	}
	// the calls must have been measured
	nocalls := filepath.Join(dir, "nocalls.json")
	if err := os.WriteFile(nocalls, []byte(`{"languages":["go"],"no_truth":[],"flow":{"go":{"rows":1,"total":{},"contexts":{}}},"calls":null}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := run("-counts", nocalls, "-baseline", baseline); code != 1 || !strings.Contains(out, "no calls") {
		t.Errorf("no calls: %d %s", code, out)
	}
	for _, args := range [][]string{{}, {"-counts", counts, "-langs", "go", "-update"}, {"-base", baseline, "-counts", counts}, {"-counts", counts, "-warn"}} {
		if code, _ := run(args...); code != 2 {
			t.Errorf("%v: %d, want 2", args, code)
		}
	}
}

// extra_context is the part of extra that only the flow layer's context edges give; extra - extra_context (extra_structure) is guarded apart, so that a
// fall of one layer does not pay for a rise of the other, and a baseline that had extra_context keeps it.
func TestCombosRatchetExtraContext(t *testing.T) {
	two := 2
	base := comboBase()
	g := base["go"]
	g.Extra, g.ExtraContext = 3, &two
	base["go"] = g

	if got := CheckCombosRatchet(base, measured(cloneCombos(t, base)), nil); len(got) != 0 {
		t.Fatalf("the same counts: %v", got)
	}
	// extra stays 3, but one extra edge moved from the context layer to the structure layer: extra_context got better, extra_structure got worse
	one := 1
	now := cloneCombos(t, base)
	g = now["go"]
	g.ExtraContext = &one
	now["go"] = g
	got := strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n")
	if !strings.Contains(got, "go calls: extra_structure 1 -> 2 (worse)") {
		t.Errorf("a rise of the structure layer paid for by a fall of extra_context: %q", got)
	}
	// extra_context rises with extra
	now = cloneCombos(t, base)
	three := 3
	g = now["go"]
	g.Extra, g.ExtraContext = 4, &three
	now["go"] = g
	got = strings.Join(CheckCombosRatchet(base, measured(now), nil), "\n")
	if !strings.Contains(got, "go calls: extra_context 2 -> 3 (worse)") || strings.Contains(got, "extra_structure") {
		t.Errorf("a rise of extra_context only: %q", got)
	}
	// the baseline of the base had extra_context: this change may not drop it
	now = cloneCombos(t, base)
	g = now["go"]
	g.ExtraContext = nil
	now["go"] = g
	if bad := strings.Join(CheckCombosBaselineAgainstBase(base, now), "\n"); !strings.Contains(bad, "go calls: extra_context is in the baseline of the base, but gone") {
		t.Errorf("a dropped extra_context: %q", bad)
	}
	// a baseline from before it was added does not guard it
	old := comboBase()
	if got := CheckCombosRatchet(old, measured(cloneCombos(t, base)), nil); len(got) != 0 && strings.Contains(strings.Join(got, "\n"), "extra_structure") {
		t.Errorf("an old baseline guards extra_structure: %v", got)
	}
}
