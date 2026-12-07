package main

import (
	"fmt"
	"sort"
)

// match_caveat in the ratchet. It has two sides that are better (it rises when an uncertain_miss becomes a match with a caveat, and it falls when a
// match_caveat becomes a match), so it is not judged by more or less: a measured number that differs from the baseline fails until the baseline is
// rewritten in the same change (benchcmp ratchet -update), the same way a count that got better does. That keeps the baseline from going stale.

// caveatHead is the line before the languages whose match_caveat differs from the baseline.
const caveatHead = "different from the baseline in match_caveat (it has no worse side: it rises from uncertain_miss and falls to match), but the baseline was not updated in this change:"

// changedCaveats returns a line for each language that is on both sides and whose match_caveat differs, sorted by language. With langs, only those
// languages are read (a language on one side only is reported by checkCountsLangs).
func changedCaveats(base, now RatchetFile, langs []string) []string {
	names := langs
	if len(names) == 0 {
		for l := range base {
			names = append(names, l)
		}
	}
	names = append([]string(nil), names...)
	sort.Strings(names)
	var out []string
	for _, l := range names {
		b, inBase := base[l]
		n, inNow := now[l]
		if inBase && inNow && b.MatchCaveat != n.MatchCaveat {
			out = append(out, fmt.Sprintf("%s: match_caveat %d -> %d (changed)", l, b.MatchCaveat, n.MatchCaveat))
		}
	}
	return out
}

// checkCaveats returns the lines that make the ratchet fail for match_caveat: the head, the languages, and the hint to update the baseline.
func checkCaveats(base, now RatchetFile, langs []string) []string {
	changed := changedCaveats(base, now, langs)
	if len(changed) == 0 {
		return nil
	}
	bad := []string{caveatHead}
	for _, s := range changed {
		bad = append(bad, "  "+s)
	}
	return append(bad, updateHint)
}
