package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProgMetricsSummary(t *testing.T) {
	n := 0
	mk := func(name string, flow bool, c Class, reason string, shared, dd bool, mixed ...string) ProgRow {
		n++
		return ProgRow{Row: Row{Lang: "go", Truth: Truth{Flow: flow}, Class: c, Mixed: mixed}, Name: name, Reason: reason, Shared: shared, DataDependent: dd}
	}
	rows := []ProgRow{
		mk("docsearch", true, Match, "", false, false),
		mk("p", true, MatchCaveat, "", false, false),
		mk("p", true, UncertainMiss, "", false, false),
		mk("p", true, ImplicitReported, "", false, false),
		mk("p", true, ImplicitNotReported, "", false, false),
		mk("p", false, UncertainFalsePositive, "other-field", false, false, "container_element_imprecision@a.go:1:1", "dynamic_dispatch@a.go:2:2", "dynamic_dispatch@a.go:3:3"),
		mk("p", false, FalsePositive, "other-field", false, false),
		mk("p", false, ControlOK, "other-field", false, false),
		mk("p", false, UncertainFalsePositive, "other-request", true, false, "dynamic_dispatch@a.go:1:1"), // shared: in no rate
		mk("p", false, UncertainFalsePositive, "dead-branch", false, true, "dynamic_dispatch@a.go:1:1"),   // data dependent: in no rate
		mk("sheet", true, MatchCaveat, "", false, false),
		mk("sheet", true, SilentMiss, "", false, false),
		mk("sheet", false, UncertainFalsePositive, "other-field", false, false, "dynamic_dispatch@b.go:1:1"),
	}
	// held out per language: docsearch of Go is one of the others here, as sheet is held out
	bench := t.TempDir()
	writeFiles(t, bench, map[string]string{
		"programs/go/_meta.json":   `{"programs":{"p":{},"docsearch":{},"sheet":{"role":"holdout"}}}`,
		"programs/rust/_meta.json": `{"programs":{"p":{},"docsearch":{"role":"holdout"},"memfs":{"role":"holdout"}}}`,
	})
	held := map[string][]string{}
	for _, l := range []string{"go", "rust"} {
		h, err := progHoldout(bench, l)
		if err != nil {
			t.Fatal(err)
		}
		held[l] = h
	}
	rust := []ProgRow{mk("docsearch", true, Match, "", false, false), mk("p", true, SilentMiss, "", false, false)}
	j := countPrograms([]progResult{{Lang: "go", Rows: rows, Holdout: held["go"]}, {Lang: "rust", Rows: rust, Holdout: held["rust"]}}, false)
	var b bytes.Buffer
	if err := WriteProgSummary(&b, j); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"- holdout = go: sheet; rust: docsearch, memfs (",
		"| rust | programs | - | 0/1 (0.0%) | 0/1 (0.0%) | - | 0 | 0 |",
		"| rust | holdout | 1/1 (100.0%) | 1/1 (100.0%) | 1/1 (100.0%) | 1/1 (100.0%) | 0 | 0 |",
		// programs: real 3 (match, caveat, implicit_reported) of reported 5 (+ fp + ufp); detection 2/3; with the implicit rows 3/5; no caveat 1/2
		"| go | programs | 3/5 (60.0%) | 2/3 (66.7%) | 3/5 (60.0%) | 1/2 (50.0%) | 1 | 1 |",
		// holdout: real 1 of reported 2; detection 1/2
		"| go | holdout | 1/2 (50.0%) | 1/2 (50.0%) | 1/2 (50.0%) | 0/1 (0.0%) | 0 | 0 |",
		"| go | total | 4/7 (57.1%) | 3/5 (60.0%) | 4/7 (57.1%) | 1/3 (33.3%) | 1 | 1 |",
		// other-field: programs 2 wrong of 3 controls; the control of the holdout is not broken down by reason; the shared row is counted apart
		"| other-field | 2/3 | 0/0 | 2/3 | 0 |",
		"| (holdout, total only) | 0/0 | 1/1 | 1/1 | 0 |",
		"| other-request | 0/0 | 0/0 | 0/0 | 1 |",
		// a row with two notes of one kind counts once for the kind; the row with none is counted by itself
		"| dynamic_dispatch | 1 | - | 1 |",
		"| container_element_imprecision | 1 | - | 1 |",
		"| (none declared) | 1 | - | 1 |",
		"| false-positive rows | 2 | 1 | 3 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	var b2 bytes.Buffer
	if err := WriteProgSummary(&b2, j); err != nil {
		t.Fatal(err)
	}
	if b2.String() != out {
		t.Error("the summary is not the same twice")
	}
}
