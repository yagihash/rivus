package main

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestScenarioOf(t *testing.T) {
	if got := scenarioOf("req-ok--r-name--k-name", "r-name", "k-name"); got != "req-ok" {
		t.Fatalf("scenario %q", got)
	}
}

func TestMarkSharedAndCounts(t *testing.T) {
	a, b := Pos{"a.go", 1, 1}, Pos{"a.go", 2, 1}
	mk := func(id string, flow bool, c Class, reason string, sink Pos) ProgRow {
		return ProgRow{Row: Row{Lang: "go", Truth: Truth{ID: id, Flow: flow, Source: a, Sink: sink}, Class: c}, Name: "p", Reason: reason}
	}
	rows := []ProgRow{
		mk("s1--x--y", true, Match, "", b),
		mk("s2--x--y", false, FalsePositive, "other-request", b), // same places as a row that flows: shared
		mk("s2--x--z", false, FalsePositive, "sanitised", Pos{"a.go", 3, 1}),
	}
	markShared(rows)
	if !rows[1].Shared || rows[0].Shared || rows[2].Shared {
		t.Fatalf("shared: %v %v %v", rows[0].Shared, rows[1].Shared, rows[2].Shared)
	}
	j := countPrograms([]progResult{{Lang: "go", Rows: rows}}, false)
	c := j.Flow["go"].Programs["p"]
	if c.Rows != 3 || c.Classes["match"] != 1 || c.Classes["false_positive"] != 1 || c.Classes[classControlShared] != 1 {
		t.Fatalf("counts %+v", c)
	}
	if c.Reasons["other-request"][classControlShared] != 1 || c.Reasons["sanitised"]["false_positive"] != 1 || len(c.Reasons) != 2 {
		t.Fatalf("reasons %+v", c.Reasons)
	}
	var w1, w2 bytes.Buffer
	for _, w := range []*bytes.Buffer{&w1, &w2} {
		if err := WriteProgTSV(w, []progResult{{Lang: "go", Rows: rows}}); err != nil {
			t.Fatal(err)
		}
	}
	if w1.String() != w2.String() || !strings.Contains(w1.String(), "\tother-request\ttrue\t") {
		t.Fatalf("tsv:\n%s", w1.String())
	}
}

// The summary gives the controls per program and reason (not only per language), so that a program's uncertain_false_positive and control_ok are read from the log.
func TestProgSummaryControlsPerProgram(t *testing.T) {
	mk := func(name, id string, c Class, reason string) ProgRow {
		return ProgRow{Row: Row{Lang: "go", Truth: Truth{ID: id, Flow: false, Source: Pos{"a.go", 1, 1}, Sink: Pos{"a.go", len(id), 1}}, Class: c}, Name: name, Reason: reason}
	}
	rows := []ProgRow{
		mk("p", "s1--a--b", UncertainFalsePositive, "sanitised"),
		mk("q", "s1--a--bb", ControlOK, "sanitised"),
		mk("q", "s1--a--bbb", ControlOK, "dead-branch"),
	}
	j := countPrograms([]progResult{{Lang: "go", Rows: rows}}, false)
	var w bytes.Buffer
	if err := WriteProgSummary(&w, j); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| p | sanitised | 0 | 1 | 0 | 0 |", "| q | sanitised | 0 | 0 | 1 | 0 |", "| q | dead-branch | 0 | 0 | 1 | 0 |", "| total | sanitised | 0 | 1 | 1 | 0 |"} {
		if !strings.Contains(w.String(), want) {
			t.Errorf("summary lacks %q:\n%s", want, w.String())
		}
	}
}

func TestDistinctCalls(t *testing.T) {
	site, callee := Pos{"a.go", 1, 1}, Pos{"b.go", 2, 2}
	rows := []CallTruth{{Fixture: "p", Site: site, Callee: callee, Name: "f"}, {Fixture: "p", Site: site, Callee: callee, Name: "f"}, {Fixture: "p", Site: site, Callee: callee, Name: "f", Implicit: true}}
	if got := distinctCalls(rows, "p"); len(got) != 2 {
		t.Fatalf("%d rows", len(got))
	}
}

func TestCutHop(t *testing.T) {
	hops := []progHop{{Site: "a.go:1:1", Callee: "b.go:2:2 f", Edge: "arg-param"}, {Site: "b.go:3:3", Callee: "c.go:4:4 g", Edge: "dispatch"}}
	by := map[[2]string]CallClass{{"a.go:1:1", "b.go:2:2 f"}: CallEdgeFound, {"b.go:3:3", "c.go:4:4 g"}: CallSilentMiss}
	if got := cutHop(hops, by); got != "2/2 dispatch c.go:4:4 g" {
		t.Fatalf("cut %q", got)
	}
	by[[2]string{"b.go:3:3", "c.go:4:4 g"}] = CallEdgeFound
	if got := cutHop(hops, by); got != "" {
		t.Fatalf("cut %q", got)
	}
}

func TestProgRel(t *testing.T) {
	progWS.Store("/tmp/ws/dart-programs")
	defer progWS.Store("")
	if got, ok := progRel("/tmp/ws/dart-programs/reqhandler/fakes/db.dart"); !ok || got != "fakes/db.dart" {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok := progRel("/elsewhere/rt.dart"); ok {
		t.Fatal("a file outside the workspace has no relative name")
	}
	if got := fileKey("/tmp/ws/dart-programs/reqhandler/main.dart"); got != "main.dart" {
		t.Fatalf("%q", got)
	}
}

func TestProgramsRatchet(t *testing.T) {
	counts := func(silent int) progMeasured {
		return progMeasured{File: ProgramsRatchetFile{"go": {"p": {Flow: &ProgFlowBaseline{Baseline: Baseline{SilentMiss: silent, Match: 3, MatchCaveat: 1}, ControlOK: 2}, Calls: &ProgCallsBaseline{Edge: 5, Extra: 1}}}}, Rows: map[string]int{"go": 4}, Lines: map[string]int{"go": 6}}
	}
	base := counts(1).File
	if bad := CheckProgramsRatchet(base, counts(1), []string{"go"}); len(bad) != 0 {
		t.Fatalf("the same counts: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, counts(2), []string{"go"}); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "go/p flow: silent_miss 1 -> 2 (worse)") {
		t.Fatalf("worse: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, counts(0), nil); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "(better)") {
		t.Fatalf("better: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, counts(1), []string{"go", "dart"}); len(bad) == 0 {
		t.Fatal("a language of -langs that is neither in the baseline nor measured must fail")
	}
	// the baseline of a change must not be worse than the one of its base
	if bad := checkCountsAgainstBase(base.allCounts(), counts(2).File.allCounts()); len(bad) == 0 {
		t.Fatal("a worse baseline must fail")
	}
}

// control_ok is guarded like match: fewer fails, more fails until the baseline is rewritten.
func TestProgramsRatchetControlOK(t *testing.T) {
	mk := func(n int) progMeasured {
		return progMeasured{File: ProgramsRatchetFile{"go": {"p": {Flow: &ProgFlowBaseline{ControlOK: n}}}}, Rows: map[string]int{"go": 1}}
	}
	base := mk(5).File
	if bad := CheckProgramsRatchet(base, mk(4), []string{"go"}); !strings.Contains(strings.Join(bad, "\n"), "control_ok 5 -> 4 (worse)") {
		t.Fatalf("fewer: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, mk(6), []string{"go"}); !strings.Contains(strings.Join(bad, "\n"), "control_ok 5 -> 6 (better)") {
		t.Fatalf("more: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, mk(5), []string{"go"}); len(bad) != 0 {
		t.Fatalf("same: %v", bad)
	}
}

func TestProgramsRatchetUpdateKeepsOtherSide(t *testing.T) {
	merged := ProgramsRatchetFile{"go": {"p": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 1}}, FlowDefault: &ProgFlowBaseline{Baseline: Baseline{Match: 9}}}}}
	mergeProgUpdate(merged, progMeasured{File: ProgramsRatchetFile{"go": {"p": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 2}}}}}})
	if merged["go"]["p"].Flow.Match != 2 || merged["go"]["p"].FlowDefault.Match != 9 {
		t.Fatalf("%+v", merged["go"]["p"])
	}
	mergeProgUpdate(merged, progMeasured{Default: true, File: ProgramsRatchetFile{"go": {"p": {FlowDefault: &ProgFlowBaseline{Baseline: Baseline{Match: 4}}}}}})
	if merged["go"]["p"].Flow.Match != 2 || merged["go"]["p"].FlowDefault.Match != 4 {
		t.Fatalf("%+v", merged["go"]["p"])
	}
}

// The real baseline reads, every side of it is a side that the check judges, and moving any judged number by 1 makes the check fail.
func TestRealProgramsBaseline(t *testing.T) {
	f, err := readProgramsBaselineFile("../bench/baselines/programs")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.allCounts()) == 0 {
		t.Fatal("no counts")
	}
	for l, progs := range f {
		for n, b := range progs {
			if b.Flow == nil || b.Calls == nil || b.FlowDefault == nil {
				t.Errorf("%s/%s: a side is missing (flow, calls and flow_default are all measured)", l, n)
			}
		}
	}
	var b bytes.Buffer
	if err := WriteProgramsBaseline(&b, f); err != nil {
		t.Fatal(err)
	}
	got, err := realBaselineFile("../bench/baselines/programs")
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(got) {
		t.Error("baselines/programs is not the bytes that -update writes")
	}
	base := f.allCounts()
	for k, ms := range base {
		for i, m := range ms {
			moved := countSet{}
			for k2, v := range base {
				moved[k2] = slices.Clone(v)
			}
			moved[k][i].value++
			if bad := checkCounts(base, moved, ""); len(bad) == 0 {
				t.Errorf("%s: %s moved by 1 is not caught", k, m.name)
			}
		}
	}
}

func TestDartProgDeclPlace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/a.dart", []byte("class A {\n  /// doc\n  /// more\n  @override\n  void m() {}\n  void n() {}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := dartProgDeclPlace(dir)
	if got := f(Pos{"a.dart", 2, 3}); got.Line != 5 {
		t.Fatalf("a doc comment and an annotation: %v", got)
	}
	if got := f(Pos{"a.dart", 6, 3}); got.Line != 6 {
		t.Fatalf("a place at the name stays: %v", got)
	}
	if got := f(Pos{"missing.dart", 2, 3}); got.Line != 2 {
		t.Fatalf("an unreadable file stays: %v", got)
	}
}

// The two Dart declaration movers differ only in the lines they skip: on a file with annotations only they give the same place.
func TestDartDeclMoversAgree(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/a.dart", []byte("class A {\n  @a\n  @b\n  void m() {}\n  void n() {}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, g := dartDeclPlace(dir), dartProgDeclPlace(dir)
	for line := 0; line <= 8; line++ {
		if a, b := f(Pos{"a.dart", line, 3}), g(Pos{"a.dart", line, 3}); a != b {
			t.Errorf("line %d: %v != %v", line, a, b)
		}
	}
}

// extra_context (the extra edges that only the flow layer's context edges give) is guarded for a program that has it, apart from extra: one more of either
// fails, and a baseline from before it (no pointer) guards nothing of it.
func TestProgramsRatchetExtraContext(t *testing.T) {
	two := 2
	mk := func(extra int, ctx *int) progMeasured {
		return progMeasured{File: ProgramsRatchetFile{"dart": {"p": {Calls: &ProgCallsBaseline{Edge: 5, Extra: extra, ExtraContext: ctx}}}}, Rows: map[string]int{"dart": 1}, Lines: map[string]int{"dart": 6}}
	}
	base := mk(5, &two).File
	if bad := CheckProgramsRatchet(base, mk(5, &two), []string{"dart"}); len(bad) != 0 {
		t.Fatalf("the same counts: %v", bad)
	}
	three := 3
	if bad := CheckProgramsRatchet(base, mk(5, &three), []string{"dart"}); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "dart/p calls: extra_context 2 -> 3 (worse)") {
		t.Fatalf("one more context edge: %v", bad)
	}
	if bad := CheckProgramsRatchet(base, mk(6, &two), []string{"dart"}); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "dart/p calls: extra 5 -> 6 (worse)") {
		t.Fatalf("one more extra edge of the structure layer: %v", bad)
	}
	// a context edge less and a structure edge more: extra is the same, the structure layer is worse
	one := 1
	if bad := CheckProgramsRatchet(base, mk(5, &one), []string{"dart"}); !strings.Contains(strings.Join(bad, "\n"), "dart/p calls: extra_structure 3 -> 4 (worse)") {
		t.Fatalf("structure one more, context one less: %v", bad)
	}
	old := mk(5, nil).File
	if bad := CheckProgramsRatchet(old, mk(5, &three), []string{"dart"}); len(bad) != 0 {
		t.Fatalf("a baseline without extra_context must not guard it: %v", bad)
	}
}

// Dropping extra_context from a programs baseline must fail against the base (a missing metric reads as 0, which looks better).
func TestProgramsAgainstBaseExtraContextGone(t *testing.T) {
	two := 2
	mk := func(ctx *int) ProgramsRatchetFile {
		return ProgramsRatchetFile{"dart": {"p": {Calls: &ProgCallsBaseline{Edge: 5, Extra: 2, ExtraContext: ctx}}}}
	}
	if bad := goneExtraContext(mk(&two), mk(nil)); len(bad) != 1 || !strings.Contains(bad[0], "dart/p calls: extra_context is in the baseline of the base") {
		t.Fatalf("dropped extra_context: %v", bad)
	}
	if bad := goneExtraContext(mk(&two), mk(&two)); len(bad) != 0 {
		t.Fatalf("kept: %v", bad)
	}
	if bad := goneExtraContext(mk(nil), mk(&two)); len(bad) != 0 {
		t.Fatalf("added: %v", bad)
	}
}
