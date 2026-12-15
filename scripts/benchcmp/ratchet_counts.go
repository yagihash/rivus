package main

import (
	"fmt"
	"sort"
	"strings"
)

// goneMetric is the metric of a loosen.json entry that lets a program (or a context) of the base be gone from the baseline of the change.
const goneMetric = "gone"

// The part of the ratchet that the flows (baselines/flow) and the calls (baselines/calls) share: a language has a list of guarded counts, and the
// two checks (the counts against the baseline, the baseline against the one of the base) read only that list.

// countMetric is a guarded count: its name in the file, its value, and whether a higher value is the better one.
type countMetric struct {
	name           string
	value          int
	higherIsBetter bool
}

// metrics is the counts of a language. A side may list fewer metrics than the other (a baseline from before a count was added): it is compared over
// the metrics of the base side, and a metric that the other side does not list reads as 0.
type metrics []countMetric

func (m metrics) at(i int) int {
	if i < len(m) {
		return m[i].value
	}
	return 0
}

// countSet is the guarded counts of each language, in the order they are reported. Both sides of a comparison list the same metrics in the same order.
type countSet map[string]metrics

func (s countSet) langs() []string {
	names := make([]string, 0, len(s))
	for l := range s {
		names = append(names, l)
	}
	sort.Strings(names)
	return names
}

// checkCounts compares now with base. It returns the lines that make the check fail: a count that got worse, a count that got better while the baseline
// still holds the old number (then hint is added), and a language that is on one side only.
func checkCounts(base, now countSet, hint string) []string {
	langs := map[string]bool{}
	for l := range base {
		langs[l] = true
	}
	for l := range now {
		langs[l] = true
	}
	names := make([]string, 0, len(langs))
	for l := range langs {
		names = append(names, l)
	}
	sort.Strings(names)
	var bad, worse, better []string
	for _, l := range names {
		b, inBase := base[l]
		n, inNow := now[l]
		switch {
		case !inBase:
			bad = append(bad, fmt.Sprintf("%s: measured, but it is not in the baseline", l))
			continue
		case !inNow:
			bad = append(bad, fmt.Sprintf("%s: it is in the baseline, but it was not measured", l))
			continue
		}
		for i, m := range b {
			from, to := m.value, n.at(i)
			switch {
			case from == to:
			case (to > from) == m.higherIsBetter:
				better = append(better, fmt.Sprintf("%s: %s %d -> %d (better)", l, m.name, from, to))
			default:
				worse = append(worse, fmt.Sprintf("%s: %s %d -> %d (worse)", l, m.name, from, to))
			}
		}
	}
	if len(worse) > 0 {
		bad = append(bad, "worse than the baseline:")
		for _, s := range worse {
			bad = append(bad, "  "+s)
		}
	}
	if len(better) > 0 {
		bad = append(bad, "better than the baseline, but the baseline was not updated in this change:")
		for _, s := range better {
			bad = append(bad, "  "+s)
		}
		bad = append(bad, hint)
	}
	return bad
}

// checkCountsAgainstBase returns the lines that make the check of a baseline against the one of its base fail: a language of the base that is gone, and
// a count that got worse in pr. A language that only pr has is not judged.
func checkCountsAgainstBase(base, pr countSet) []string {
	var bad []string
	for _, l := range base.langs() {
		p, ok := pr[l]
		if !ok {
			// A program or a context whose row the ground truth took away (n/a) is a gone key that the user can approve with metric "gone" (from 1, to 0).
			// A whole language that is gone is never loosened.
			if strings.Contains(l, "/") && loosened(l, goneMetric, 1, 0) {
				continue
			}
			msg := fmt.Sprintf("%s: it is in the baseline of the base, but it is gone from the baseline of this change", l)
			if strings.Contains(l, "/") {
				msg += `; if the ground truth took it away on purpose, approve it with an entry of loosen.json (metric "gone", from 1, to 0)`
			}
			bad = append(bad, msg)
			continue
		}
		for i, m := range base[l] {
			if v := p.at(i); (v > m.value) != m.higherIsBetter && v != m.value && !loosened(l, m.name, m.value, v) {
				bad = append(bad, fmt.Sprintf("%s: %s %d -> %d (worse)", l, m.name, m.value, v))
			}
		}
	}
	return bad
}
