package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A rule of a file that the user gave, which names nothing of the program, finds nothing and used to say nothing. Its row is in
// summary.unmatched_rules and a line of stderr says so; the rows that the program meets (here through the aliases of the IR) are not
// there, and the built-in rules never are. The exit code and the findings are the same.
func TestUnmatchedRulesAreSaid(t *testing.T) {
	t.Parallel()
	// a row for the implementations of a method that the program lacks: a model file has no key for it in Rust, so it is
	// written here
	implRow := filepath.Join(t.TempDir(), "impl.yaml")
	write(t, implRow, "ruleset: test/unmatched-impl@1\nsinks:\n  - symbol: lib::missing_interface_method\n    match: implementations\n    category: test\n")
	rules := []string{
		"-rules", "../../testdata/ir/unmatched_rules.yaml", "-rules", "../../testdata/ir/unmatched_rules.rules.yaml",
		"-rules", implRow,
	}
	args := append([]string{"analyze", "-ir", "../../testdata/ir/rust_reexport.jsonl"}, rules...)
	run := func(t *testing.T, args []string) (report.Report, string, int) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			ee, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			code = ee.ExitCode()
		}
		var rep report.Report
		if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
			t.Fatalf("%v\n%s", err, stderr.String())
		}
		return rep, stderr.String(), code
	}
	rep, stderr, code := run(t, args)
	want := []report.UnmatchedRule{
		{Role: "sanitizer", Symbol: "lib::missing_sanitizer"},
		{Role: "sink", Symbol: "lib::inner::sink/v*"},
		{Role: "sink", Symbol: "lib::missing_sink"},
		{Role: "sink", Symbol: "lib::nothing/v*"},
		{Role: "source", Kind: "param_type", Type: "lib::MissingRequest"},
		{Role: "source", Kind: "call_result", Symbol: "lib::inner::missing_source"},
	}
	for i := range want {
		want[i].File = "../../testdata/ir/unmatched_rules.yaml"
	}
	got := rep.Summary.UnmatchedRules
	if len(got) != len(want) {
		t.Fatalf("unmatched_rules = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("unmatched_rules[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	if !strings.Contains(stderr, "6 rule(s) of your rule files met nothing") || !strings.Contains(stderr, "lib::missing_sink") {
		t.Errorf("stderr does not say it:\n%s", stderr)
	}
	// the same findings and exit code as with the rows that meet the program only
	base, _, baseCode := run(t, []string{"analyze", "-ir", "../../testdata/ir/rust_reexport.jsonl", "-rules", "../../testdata/ir/rust_reexport_rules.yaml", "-rules", "../../testdata/ir/rust_reexport_rules.rules.yaml"})
	if len(rep.Findings) != 1 || len(base.Findings) != 1 || code != baseCode {
		t.Errorf("findings = %d (base %d), exit code = %d (base %d): the met rows still find the flow, and the exit code does not change", len(rep.Findings), len(base.Findings), code, baseCode)
	}

	// without the aliases of the IR the met rows meet nothing either, and it is said
	noAlias := filepath.Join(t.TempDir(), "p.jsonl")
	b, err := os.ReadFile("../../testdata/ir/rust_reexport.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	var kept []string
	for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
		if !strings.Contains(l, `"type_alias"`) {
			kept = append(kept, l)
		}
	}
	write(t, noAlias, strings.Join(kept, "\n")+"\n")
	rep, _, _ = run(t, append([]string{"analyze", "-ir", noAlias}, rules...))
	if n := len(rep.Summary.UnmatchedRules); n != 8 || len(rep.Findings) != 0 {
		t.Errorf("without aliases: unmatched = %d, findings = %d, want 8, 0", n, len(rep.Findings))
	}
}

// A run with the built-in rules only says nothing about rules that met nothing.
func TestUnmatchedRulesNotSaidForBuiltin(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(binary, "analyze", "-ir", "../../testdata/ir/rust_reexport.jsonl")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	_ = cmd.Run()
	var rep report.Report
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Summary.UnmatchedRules) != 0 || strings.Contains(stderr.String(), "met nothing") {
		t.Errorf("builtin rules were said: %+v\n%s", rep.Summary.UnmatchedRules, stderr.String())
	}
}
