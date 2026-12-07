package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckBaselineAgainstBase(t *testing.T) {
	base := RatchetFile{"go": bl(5, 3, 100), "dart": bl(7, 2, 50)}
	with := func(l string, b Baseline) RatchetFile {
		pr := RatchetFile{"go": base["go"], "dart": base["dart"]}
		pr[l] = b
		return pr
	}
	tests := []struct {
		name string
		pr   RatchetFile
		want []string // substrings of the lines; none: passes
	}{
		{"same", with("go", bl(5, 3, 100)), nil},
		{"better", with("go", bl(4, 2, 101)), nil},
		{"match_caveat is not judged", with("go", Baseline{SilentMiss: 5, FalsePositive: 3, Match: 100, MatchCaveat: 9}), nil},
		{"new language", RatchetFile{"go": base["go"], "dart": base["dart"], "rust": bl(1, 1, 1)}, nil},
		{"silent_miss up", with("go", bl(6, 3, 100)), []string{"go: silent_miss 5 -> 6 (worse)"}},
		{"false_positive up", with("dart", bl(7, 3, 50)), []string{"dart: false_positive 2 -> 3 (worse)"}},
		{"match down", with("go", bl(5, 3, 99)), []string{"go: match 100 -> 99 (worse)"}},
		{"language gone", RatchetFile{"go": base["go"]}, []string{"dart: it is in the baseline of the base"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bad := CheckBaselineAgainstBase(base, tt.pr)
			if len(tt.want) == 0 {
				if len(bad) != 0 {
					t.Fatalf("want a pass, got %v", bad)
				}
				return
			}
			got := strings.Join(bad, "\n")
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in %q", w, got)
				}
			}
		})
	}
}

func TestBaselineAgainstBaseMain(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, f RatchetFile) string {
		p := filepath.Join(dir, name)
		var buf bytes.Buffer
		if err := WriteBaseline(&buf, f); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	base := write("base.json", RatchetFile{"go": bl(5, 3, 100)})
	good := write("good.json", RatchetFile{"go": bl(5, 3, 101)})
	worse := write("worse.json", RatchetFile{"go": bl(6, 3, 100)})
	run := func(b, p string) (int, string) {
		var out, errb bytes.Buffer
		code := baselineAgainstBaseMain(b, p, false, "", &out, &errb)
		return code, out.String() + errb.String()
	}
	if code, out := run(base, good); code != 0 {
		t.Errorf("good: code %d: %s", code, out)
	}
	if code, out := run(base, worse); code != 1 || !strings.Contains(out, "silent_miss 5 -> 6") {
		t.Errorf("worse: code %d: %s", code, out)
	}
	caveat := write("caveat.json", RatchetFile{"go": {SilentMiss: 5, FalsePositive: 3, Match: 100, MatchCaveat: 7}})
	if code, out := run(base, caveat); code != 0 || !strings.Contains(out, "go: match_caveat 0 -> 7 (changed)") {
		t.Errorf("a match_caveat that moved is printed and passes: code %d: %s", code, out)
	}
	if code, _ := run(filepath.Join(dir, "missing.json"), good); code != 1 {
		t.Errorf("a missing base must fail, got %d", code)
	}
}

func TestBaselineAgainstBaseWarn(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	base := write("base.json", `{"go":{"silent_miss":0,"false_positive":1,"match":10,"match_caveat":0}}`)
	worse := write("worse.json", `{"go":{"silent_miss":0,"false_positive":2,"match":9,"match_caveat":1}}`)
	rows := write("rows.tsv", "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\tuncertainty_kinds\n"+
		"go\ta.go\tflow\tr1\tf\ta.go:3:1\ta.go:4:1\ttrue\tfalse\tfalse_positive\tfalse\tfalse\t\n"+
		"go\ta.go\tflow\tr2\tf\ta.go:5:1\ta.go:6:1\ttrue\tfalse\tmatch\tfalse\tfalse\t\n"+
		"dart\ta.dart\tflow\tr3\tf\ta.dart:5\ta.dart:6\ttrue\tfalse\tfalse_positive\tfalse\tfalse\tk1,k2\n")
	var out, errb bytes.Buffer
	if code := baselineAgainstBaseMain(base, worse, true, rows, &out, &errb); code != 0 {
		t.Fatalf("warn: code %d: %s%s", code, out.String(), errb.String())
	}
	got := out.String()
	for _, w := range []string{"WARN", "go: false_positive 1 -> 2 (worse)", "go: match 10 -> 9 (worse)", "r1\ta.go:3:1 -> a.go:4:1\tfalse_positive\t"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
	if strings.Contains(got, "r2") || strings.Contains(got, "r3") {
		t.Errorf("a row of a class that did not move, or of another language, is listed: %q", got)
	}
	// a baseline that cannot be read still fails with -warn
	out.Reset()
	if code := baselineAgainstBaseMain(filepath.Join(dir, "missing.json"), worse, true, "", &out, &errb); code != 1 {
		t.Errorf("a missing base must fail with warn, got %d", code)
	}
	// a language of the base that is gone from the baseline fails even with -warn
	goneBase := write("gone-base.json", `{"go":{"silent_miss":0,"false_positive":1,"match":10,"match_caveat":0},"dart":{"silent_miss":0,"false_positive":0,"match":1,"match_caveat":0}}`)
	out.Reset()
	errb.Reset()
	if code := baselineAgainstBaseMain(goneBase, base, true, "", &out, &errb); code != 1 || !strings.Contains(errb.String(), "dart") {
		t.Errorf("a gone language must fail with warn, got %d: %s%s", code, out.String(), errb.String())
	}
	// a baseline that is not worse says ok
	out.Reset()
	if code := baselineAgainstBaseMain(base, base, true, "", &out, &errb); code != 0 || !strings.Contains(out.String(), "ok") {
		t.Errorf("same: %d %s", code, out.String())
	}
}
