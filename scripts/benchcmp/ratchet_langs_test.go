package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRatchetLangs(t *testing.T) {
	if l, err := parseRatchetLangs(""); err != nil || l != nil {
		t.Errorf("empty: %v %v", l, err)
	}
	if l, err := parseRatchetLangs("go,rust"); err != nil || len(l) != 2 || l[0] != "go" || l[1] != "rust" {
		t.Errorf("two: %v %v", l, err)
	}
	for _, bad := range []string{"go,", ",go", "go,,dart", "go,go"} {
		if _, err := parseRatchetLangs(bad); err == nil {
			t.Errorf("%q must be an error", bad)
		}
	}
}

// The flows: a job that measured one language checks that language only, and a language of the list that was not measured fails.
func TestCheckRatchetLangs(t *testing.T) {
	base := RatchetFile{"go": bl(5, 3, 100), "dart": bl(7, 2, 50), "rust": bl(1, 1, 1)}
	goOnly := RatchetFile{"go": base["go"]}
	if got := CheckRatchetLangs(base, goOnly, []string{"go"}); len(got) != 0 {
		t.Errorf("a subset that is the same as the baseline must pass: %v", got)
	}
	if got := CheckRatchet(base, goOnly); len(got) == 0 {
		t.Error("without -langs a language that was not measured must still fail")
	}
	// a worse (and a better) count of the language of the job fails
	worse := RatchetFile{"go": bl(6, 3, 100)}
	if got := strings.Join(CheckRatchetLangs(base, worse, []string{"go"}), "\n"); !strings.Contains(got, "go: silent_miss 5 -> 6 (worse)") {
		t.Errorf("worse: %q", got)
	}
	better := RatchetFile{"go": bl(4, 3, 100)}
	if got := strings.Join(CheckRatchetLangs(base, better, []string{"go"}), "\n"); !strings.Contains(got, "go: silent_miss 5 -> 4 (better)") {
		t.Errorf("better: %q", got)
	}
	// a language of the list that was not measured (or has no row) fails
	if got := strings.Join(CheckRatchetLangs(base, goOnly, []string{"go", "dart"}), "\n"); !strings.Contains(got, "dart: it is in the baseline, but it was not measured") {
		t.Errorf("not measured: %q", got)
	}
	// a language of the list that is not in the baseline fails
	if got := strings.Join(CheckRatchetLangs(RatchetFile{"go": base["go"]}, base, []string{"go", "dart"}), "\n"); !strings.Contains(got, "dart: measured, but it is not in the baseline") {
		t.Errorf("not in the baseline: %q", got)
	}
	// a language that is neither in the baseline nor measured must not pass quietly
	if got := strings.Join(CheckRatchetLangs(base, goOnly, []string{"go", "swift"}), "\n"); !strings.Contains(got, "swift") {
		t.Errorf("neither: %q", got)
	}
	// a language that was measured but is not in the list fails (the job and its list disagree)
	if got := strings.Join(CheckRatchetLangs(base, base, []string{"go"}), "\n"); !strings.Contains(got, "dart: measured, but it is not in the baseline") {
		t.Errorf("measured outside the list: %q", got)
	}
}

func TestCheckCallsRatchetLangs(t *testing.T) {
	base := CallsRatchetFile{"go": cbls(5, 2, 100, 7, 0, 0), "dart": cbls(9, 1, 50, 3, 20, 4)}
	goOnly := CallsRatchetFile{"go": base["go"]}
	if got := CheckCallsRatchetLangs(base, goOnly, []string{"go"}); len(got) != 0 {
		t.Errorf("same subset: %v", got)
	}
	if got := CheckCallsRatchet(base, goOnly); len(got) == 0 {
		t.Error("without -langs a language that was not measured must still fail")
	}
	worse := CallsRatchetFile{"dart": cbls(10, 1, 50, 3, 20, 4)}
	if got := strings.Join(CheckCallsRatchetLangs(base, worse, []string{"dart"}), "\n"); !strings.Contains(got, "dart: silent_miss 9 -> 10 (worse)") {
		t.Errorf("worse: %q", got)
	}
	if got := CheckCallsRatchetLangs(base, goOnly, []string{"go", "dart"}); len(got) == 0 {
		t.Error("a listed language that was not measured must fail")
	}
}

// The commands: -langs on the command line, and the failure of a single language of a subset.
func TestRatchetMainLangs(t *testing.T) {
	dir := t.TempDir()
	rows := filepath.Join(dir, "rows.tsv")
	basePath := filepath.Join(dir, "baseline.json")
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (int, string) {
		var o, e bytes.Buffer
		c := ratchetMain(append(args, "-rows", rows, "-baseline", basePath), &o, &e)
		return c, o.String() + e.String()
	}
	write(rows, tsvHead+tsvRow("go", "silent_miss")+tsvRow("go", "match")+tsvRow("dart", "match"))
	if c, out := run("-update"); c != 0 {
		t.Fatal(out)
	}
	// only dart is measured
	write(rows, tsvHead+tsvRow("dart", "match"))
	if c, _ := run(); c == 0 {
		t.Error("without -langs the unmeasured go must fail")
	}
	if c, out := run("-langs", "dart"); c != 0 {
		t.Errorf("dart only: %s", out)
	}
	// a worse dart fails the dart job
	write(rows, tsvHead+tsvRow("dart", "silent_miss")+tsvRow("dart", "match"))
	if c, out := run("-langs", "dart"); c == 0 || !strings.Contains(out, "dart: silent_miss 0 -> 1") {
		t.Errorf("worse dart: %d %s", c, out)
	}
	// the list names a language with no row: it fails, it does not pass on nothing
	write(rows, tsvHead+tsvRow("dart", "match"))
	if c, out := run("-langs", "dart,go"); c == 0 || !strings.Contains(out, "go: it is in the baseline, but it was not measured") {
		t.Errorf("go has no row: %d %s", c, out)
	}
	if c, _ := run("-langs", "dart,"); c != 2 {
		t.Errorf("a bad list is a usage error, got %d", c)
	}
	if c, _ := run("-langs", "dart", "-update"); c != 2 {
		t.Errorf("-langs with -update is a usage error, got %d", c)
	}
}

func TestCallsRatchetMainLangs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := callsRatchetMain(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	bp := filepath.Join(dir, "calls-baseline.json")
	if code, out := run("-counts", write("all.json", callsJSON), "-baseline", bp, "-update"); code != 0 {
		t.Fatal(out)
	}
	dartOnly := write("dart.json", `{"dart": {"lines": 70, "edge": 50, "silent_miss": 9, "static_edge": 20, "static_silent_miss": 4, "implicit_edge": 3, "implicit_no_edge": 1}}`)
	if code, _ := run("-counts", dartOnly, "-baseline", bp); code == 0 {
		t.Error("without -langs the unmeasured go must fail")
	}
	if code, out := run("-counts", dartOnly, "-baseline", bp, "-langs", "dart"); code != 0 || !strings.Contains(out, "dart: 70 lines") {
		t.Errorf("dart only: %d %s", code, out)
	}
	worse := write("worse.json", strings.Replace(`{"dart": {"lines": 70, "edge": 50, "silent_miss": 9, "static_edge": 20, "static_silent_miss": 4, "implicit_edge": 3, "implicit_no_edge": 1}}`, `"silent_miss": 9`, `"silent_miss": 10`, 1))
	if code, out := run("-counts", worse, "-baseline", bp, "-langs", "dart"); code == 0 || !strings.Contains(out, "dart: silent_miss 9 -> 10") {
		t.Errorf("worse dart: %d %s", code, out)
	}
	if code, out := run("-counts", dartOnly, "-baseline", bp, "-langs", "dart,go"); code == 0 || !strings.Contains(out, "go: it is in the baseline, but it was not measured") {
		t.Errorf("go missing: %d %s", code, out)
	}
	if code, _ := run("-counts", dartOnly, "-baseline", bp, "-langs", "dart,,go"); code != 2 {
		t.Errorf("bad list: %d", code)
	}
}
