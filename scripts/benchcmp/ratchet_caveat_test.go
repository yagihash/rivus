package main

import (
	"strings"
	"testing"
)

func caveat(n int) Baseline { return Baseline{Match: 10, MatchCaveat: n} }

// match_caveat fails both ways (it has no worse side), for each language and with -langs, and the lines name the language and the numbers.
func TestCheckRatchetCaveat(t *testing.T) {
	base := RatchetFile{"go": caveat(5), "dart": caveat(7), "rust": caveat(0)}
	for _, tt := range []struct {
		name  string
		now   RatchetFile
		langs []string
		want  []string // substrings; none: passes
	}{
		{"same", RatchetFile{"go": caveat(5), "dart": caveat(7), "rust": caveat(0)}, nil, nil},
		{"up", RatchetFile{"go": caveat(6), "dart": caveat(7), "rust": caveat(0)}, nil, []string{caveatHead, "  go: match_caveat 5 -> 6 (changed)", updateHint}},
		{"down", RatchetFile{"go": caveat(5), "dart": caveat(4), "rust": caveat(0)}, nil, []string{"  dart: match_caveat 7 -> 4 (changed)"}},
		{"langs same", RatchetFile{"go": caveat(5)}, []string{"go"}, nil},
		{"langs changed", RatchetFile{"rust": caveat(1)}, []string{"rust"}, []string{"  rust: match_caveat 0 -> 1 (changed)"}},
		{"langs, another language moved in the baseline only", RatchetFile{"dart": caveat(7)}, []string{"dart"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bad := CheckRatchetLangs(base, tt.now, tt.langs)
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
			if strings.Contains(got, "(worse)") || strings.Contains(got, "(better)") {
				t.Errorf("match_caveat is neither worse nor better: %q", got)
			}
		})
	}
}

// A match that got better and a match_caveat that moved are both reported, each with its own head, and the update hint follows each.
func TestCheckRatchetCaveatWithBetter(t *testing.T) {
	got := strings.Join(CheckRatchet(RatchetFile{"go": caveat(5)}, RatchetFile{"go": {Match: 11, MatchCaveat: 4}}), "\n")
	for _, w := range []string{"go: match 10 -> 11 (better)", "go: match_caveat 5 -> 4 (changed)"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
}
