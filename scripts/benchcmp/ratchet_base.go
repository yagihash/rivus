package main

import (
	"fmt"
	"io"
	"os"
	"sort"
)

// The check of the baseline itself: a pull request must not make scripts/bench/baseline.json worse than the one of its base, or the ratchet could be
// passed by rewriting the numbers it compares with. Getting better, or staying the same, passes. match_caveat is not judged.

// CheckBaselineAgainstBase returns the lines that make the check fail: a language of the base that is gone, and a metric that got worse in pr.
// A language that only pr has is not judged.
func CheckBaselineAgainstBase(base, pr RatchetFile) []string {
	names := make([]string, 0, len(base))
	for l := range base {
		names = append(names, l)
	}
	sort.Strings(names)
	var bad []string
	for _, l := range names {
		b := base[l]
		p, ok := pr[l]
		if !ok {
			bad = append(bad, fmt.Sprintf("%s: it is in the baseline of the base, but it is gone from the baseline of this change", l))
			continue
		}
		if p.SilentMiss > b.SilentMiss {
			bad = append(bad, fmt.Sprintf("%s: silent_miss %d -> %d (worse)", l, b.SilentMiss, p.SilentMiss))
		}
		if p.FalsePositive > b.FalsePositive {
			bad = append(bad, fmt.Sprintf("%s: false_positive %d -> %d (worse)", l, b.FalsePositive, p.FalsePositive))
		}
		if p.Match < b.Match {
			bad = append(bad, fmt.Sprintf("%s: match %d -> %d (worse)", l, b.Match, p.Match))
		}
	}
	return bad
}

func readBaselineFile(path string) (RatchetFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := ReadBaseline(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// baselineAgainstBaseMain is `benchcmp ratchet -base BASE_BASELINE [-baseline PR_BASELINE]`; it returns the exit code.
func baselineAgainstBaseMain(basePath, prPath string, stdout, stderr io.Writer) int {
	base, err := readBaselineFile(basePath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 1
	}
	pr, err := readBaselineFile(prPath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 1
	}
	if bad := CheckBaselineAgainstBase(base, pr); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp ratchet: FAIL (the baseline of this change is worse than the one of the base)")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		fmt.Fprintln(stderr, "do not loosen the baseline in a change: see scripts/benchcmp/README.md (the baseline is loosened by the user)")
		return 1
	}
	fmt.Fprintln(stdout, "benchcmp ratchet: ok (the baseline is not worse than the one of the base)")
	return 0
}
