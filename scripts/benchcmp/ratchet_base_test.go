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
		code := baselineAgainstBaseMain(b, p, &out, &errb)
		return code, out.String() + errb.String()
	}
	if code, out := run(base, good); code != 0 {
		t.Errorf("good: code %d: %s", code, out)
	}
	if code, out := run(base, worse); code != 1 || !strings.Contains(out, "silent_miss 5 -> 6") {
		t.Errorf("worse: code %d: %s", code, out)
	}
	if code, _ := run(filepath.Join(dir, "missing.json"), good); code != 1 {
		t.Errorf("a missing base must fail, got %d", code)
	}
}
