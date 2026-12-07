package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bl(s, f, m int) Baseline { return Baseline{SilentMiss: s, FalsePositive: f, Match: m} }

func TestCheckRatchet(t *testing.T) {
	base := RatchetFile{"go": bl(5, 3, 100), "dart": bl(7, 2, 50)}
	type metric struct {
		name       string
		worse, bet func(Baseline) Baseline
	}
	metrics := []metric{
		{"silent_miss", func(b Baseline) Baseline { b.SilentMiss++; return b }, func(b Baseline) Baseline { b.SilentMiss--; return b }},
		{"false_positive", func(b Baseline) Baseline { b.FalsePositive++; return b }, func(b Baseline) Baseline { b.FalsePositive--; return b }},
		{"match", func(b Baseline) Baseline { b.Match--; return b }, func(b Baseline) Baseline { b.Match++; return b }},
	}
	for _, lang := range []string{"go", "dart"} {
		for _, m := range metrics {
			mk := func(f func(Baseline) Baseline) RatchetFile {
				now := RatchetFile{"go": base["go"], "dart": base["dart"]}
				now[lang] = f(now[lang])
				return now
			}
			if got := CheckRatchet(base, mk(func(b Baseline) Baseline { return b })); len(got) != 0 {
				t.Errorf("%s %s same: %v", lang, m.name, got)
			}
			got := strings.Join(CheckRatchet(base, mk(m.worse)), "\n")
			if !strings.Contains(got, "worse") || !strings.Contains(got, lang+": "+m.name) || strings.Contains(got, "better") {
				t.Errorf("%s %s worse: %q", lang, m.name, got)
			}
			got = strings.Join(CheckRatchet(base, mk(m.bet)), "\n")
			if !strings.Contains(got, "better") || !strings.Contains(got, lang+": "+m.name) || !strings.Contains(got, "make bench-baseline") {
				t.Errorf("%s %s better: %q", lang, m.name, got)
			}
		}
	}
}

func TestCheckRatchetCaveatAndLangs(t *testing.T) {
	base := RatchetFile{"go": bl(1, 1, 1)}
	now := RatchetFile{"go": {SilentMiss: 1, FalsePositive: 1, Match: 1, MatchCaveat: 9}}
	if got := strings.Join(CheckRatchet(base, now), "\n"); !strings.Contains(got, "go: match_caveat 0 -> 9 (changed)") || !strings.Contains(got, "make bench-baseline") {
		t.Errorf("a match_caveat that differs from the baseline must fail: %q", got)
	}
	if got := CheckRatchet(base, RatchetFile{"go": base["go"], "dart": bl(0, 0, 0)}); len(got) == 0 {
		t.Error("a language that is not in the baseline must fail")
	}
	if got := CheckRatchet(RatchetFile{"go": base["go"], "dart": bl(0, 0, 0)}, base); len(got) == 0 {
		t.Error("a language that was not measured must fail")
	}
}

const tsvHead = "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\tuncertainty_kinds\n"

func tsvRow(lang, class string) string {
	return lang + "\tf\tk\ti\tfn\ts\tt\ttrue\tfalse\t" + class + "\tfalse\tfalse\n"
}

func TestReadRows(t *testing.T) {
	in := tsvHead + tsvRow("go", "silent_miss") + tsvRow("go", "match") + tsvRow("go", "match") + tsvRow("go", "implicit_not_reported") +
		tsvRow("dart", "false_positive") + tsvRow("dart", "match_caveat") + tsvRow("dart", "control_ok")
	got, err := ReadRows(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := RatchetFile{"go": {SilentMiss: 1, Match: 2}, "dart": {FalsePositive: 1, MatchCaveat: 1}}
	if got["go"] != want["go"] || got["dart"] != want["dart"] || len(got) != 2 {
		t.Errorf("got %v, want %v", got, want)
	}
	if _, err := ReadRows(strings.NewReader(tsvHead)); err == nil {
		t.Error("no rows must be an error")
	}
	if _, err := ReadRows(strings.NewReader("a\tb\n")); err == nil {
		t.Error("a wrong header must be an error")
	}
}

func TestRatchetMain(t *testing.T) {
	dir := t.TempDir()
	rows := filepath.Join(dir, "rows.tsv")
	basePath := filepath.Join(dir, "baseline.json")
	write := func(s string) {
		if err := os.WriteFile(rows, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) (int, string) {
		var o, e bytes.Buffer
		c := ratchetMain(append(args, "-rows", rows, "-baseline", basePath), &o, &e)
		return c, o.String() + e.String()
	}
	write(tsvHead + tsvRow("go", "silent_miss") + tsvRow("go", "match"))
	if c, _ := run(); c == 0 {
		t.Error("a missing baseline must fail")
	}
	if c, out := run("-update"); c != 0 {
		t.Fatalf("update: %s", out)
	}
	first, _ := os.ReadFile(basePath)
	for i := 0; i < 2; i++ { // twice: the same verdict
		if c, out := run(); c != 0 {
			t.Fatalf("same: %s", out)
		}
	}
	write(tsvHead + tsvRow("go", "silent_miss") + tsvRow("go", "silent_miss") + tsvRow("go", "match"))
	c, out := run()
	if c == 0 || !strings.Contains(out, "silent_miss 1 -> 2") {
		t.Errorf("worse: %d %s", c, out)
	}
	write(tsvHead + tsvRow("go", "match"))
	if c, out := run(); c == 0 || !strings.Contains(out, "silent_miss 1 -> 0") {
		t.Errorf("better: %d %s", c, out)
	}
	if c, _ := run("-update"); c != 0 {
		t.Fatal("update")
	}
	if c, out := run(); c != 0 {
		t.Errorf("after update: %s", out)
	}
	// match_caveat: either way it moves fails until the baseline is updated
	for _, rs := range []string{tsvRow("go", "match") + tsvRow("go", "match_caveat"), tsvRow("go", "match_caveat") + tsvRow("go", "match_caveat")} {
		write(tsvHead + rs)
		if c, _ := run("-update"); c != 0 {
			t.Fatal("update")
		}
	}
	write(tsvHead + tsvRow("go", "match_caveat") + tsvRow("go", "match_caveat") + tsvRow("go", "match_caveat"))
	if c, out := run(); c == 0 || !strings.Contains(out, "match_caveat 2 -> 3 (changed)") {
		t.Errorf("match_caveat up: %d %s", c, out)
	}
	write(tsvHead + tsvRow("go", "match_caveat"))
	if c, out := run(); c == 0 || !strings.Contains(out, "match_caveat 2 -> 1 (changed)") {
		t.Errorf("match_caveat down: %d %s", c, out)
	}
	if c, _ := run("-update"); c != 0 {
		t.Fatal("update")
	}
	if c, out := run(); c != 0 {
		t.Errorf("after the update of match_caveat: %s", out)
	}
	if after, _ := os.ReadFile(basePath); bytes.Equal(first, after) {
		t.Error("the baseline was not rewritten")
	}
}
