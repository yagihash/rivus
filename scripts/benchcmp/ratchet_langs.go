package main

import (
	"fmt"
	"strings"
)

// The ratchet on a subset of the languages (-langs of `benchcmp ratchet` and `benchcmp calls-ratchet`). The jobs of CI measure one language each
// (BENCH_LANGS=go, ...), so the baseline, which holds every language, is read only for the languages that job measured. Without -langs nothing changes:
// every language of the baseline must be measured, and every measured language must be in the baseline (pages.yml, and the default of bench-flow.sh).

// parseRatchetLangs reads the value of -langs (a comma-separated list). An empty value is no subset. An empty name, or a name given twice, is an error.
func parseRatchetLangs(s string) ([]string, error) {
	if s == "" {
		return nil, nil
	}
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(s, ",") {
		if l == "" {
			return nil, fmt.Errorf("-langs %q has an empty language name", s)
		}
		if seen[l] {
			return nil, fmt.Errorf("-langs %q names %s twice", s, l)
		}
		seen[l] = true
		out = append(out, l)
	}
	return out, nil
}

// checkCountsLangs is checkCounts for the languages in langs only. The baseline is cut down to them; what was measured is not, so a language that was
// measured but is not in langs still fails (the job and its list disagree). A language of langs that is neither in the baseline nor measured fails too:
// a list that names nothing must not pass without checking anything. With no langs it is checkCounts.
func checkCountsLangs(base, now countSet, hint string, langs []string) []string {
	if len(langs) == 0 {
		return checkCounts(base, now, hint)
	}
	cut := countSet{}
	var bad []string
	for _, l := range langs {
		b, inBase := base[l]
		_, inNow := now[l]
		if inBase {
			cut[l] = b
		} else if !inNow {
			bad = append(bad, fmt.Sprintf("%s: it is in -langs, but it is neither in the baseline nor measured", l))
		}
	}
	return append(bad, checkCounts(cut, now, hint)...)
}
