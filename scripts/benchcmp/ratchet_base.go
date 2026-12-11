package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// The check of the baseline itself: a pull request must not make scripts/bench/baselines/flow worse than the one of its base, or the ratchet could be
// passed by rewriting the numbers it compares with. Getting better, or staying the same, passes. match_caveat is not judged here (it has no worse side,
// and the check against the measured rows already keeps it equal to the measurement): a change of it is printed, so that it is seen in the log.

// CheckBaselineAgainstBase returns the lines that make the check fail: a language of the base that is gone, and a metric that got worse in pr.
// A language that only pr has is not judged.
func CheckBaselineAgainstBase(base, pr RatchetFile) []string {
	return checkCountsAgainstBase(base.counts(), pr.counts())
}

// goneLanguages returns the languages of base that pr does not have. A warning cannot cover them: the rows of a gone language cannot be listed.
func goneLanguages(base, pr RatchetFile) []string {
	var out []string
	for l := range base {
		if _, ok := pr[l]; !ok {
			out = append(out, l)
		}
	}
	sort.Strings(out)
	return out
}

func readBaselineFile(path string) (RatchetFile, error) {
	f, err := openBaseline(path)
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

// worseClasses returns, for the lines of CheckBaselineAgainstBase, the classes of rows.tsv that moved: a silent_miss or false_positive that went up lists the
// rows of that class; a match that went down lists the rows that are not a match (they are where the rows went to).
func worseClasses(base, pr RatchetFile) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	add := func(l string, classes ...string) {
		if out[l] == nil {
			out[l] = map[string]bool{}
		}
		for _, c := range classes {
			out[l][c] = true
		}
	}
	for l, b := range base {
		p, ok := pr[l]
		if !ok {
			continue
		}
		if p.SilentMiss > b.SilentMiss {
			add(l, SilentMiss.String())
		}
		if p.FalsePositive > b.FalsePositive {
			add(l, FalsePositive.String())
		}
		if p.Match < b.Match {
			add(l, MatchCaveat.String(), SilentMiss.String(), FalsePositive.String())
		}
	}
	return out
}

// movedRows returns the lines of rows.tsv (language, fixture, id, source, sink, class, uncertainty_kinds) whose class is one of those that got worse in its language.
func movedRows(rows io.Reader, classes map[string]map[string]bool) ([]string, error) {
	sc := bufio.NewScanner(rows)
	sc.Buffer(nil, 1<<20)
	var out []string
	idx := map[string]int{}
	for n := 1; sc.Scan(); n++ {
		cols := strings.Split(sc.Text(), "\t")
		if n == 1 {
			for i, c := range cols {
				idx[c] = i
			}
			for _, k := range []string{"lang", "fixture", "id", "source", "sink", "class", "uncertainty_kinds"} {
				if _, ok := idx[k]; !ok {
					return nil, fmt.Errorf("rows.tsv: the header has no %s column", k)
				}
			}
			continue
		}
		if len(cols) <= idx["class"] {
			return nil, fmt.Errorf("rows.tsv:%d: too few columns", n)
		}
		if classes[cols[idx["lang"]]][cols[idx["class"]]] {
			out = append(out, fmt.Sprintf("%s\t%s\t%s\t%s -> %s\t%s\t%s", cols[idx["lang"]], cols[idx["fixture"]], cols[idx["id"]], cols[idx["source"]], cols[idx["sink"]], cols[idx["class"]], cols[idx["uncertainty_kinds"]]))
		}
	}
	return out, sc.Err()
}

// baselineAgainstBaseMain is `benchcmp ratchet -base BASE_BASELINE [-baseline PR_BASELINE] [-warn [-rows rows.tsv]]`; it returns the exit code.
// With warn, a baseline that is worse is a warning (exit 0): it prints the metrics that got worse and, when rowsPath is given, the rows of the classes
// that moved. A baseline that cannot be read, or one that lacks a language of the base, still fails.
func baselineAgainstBaseMain(basePath, prPath string, warn bool, rowsPath string, stdout, stderr io.Writer) int {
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
	bad := CheckBaselineAgainstBase(base, pr)
	reportLoosen(stdout)
	if len(bad) == 0 {
		fmt.Fprintln(stdout, "benchcmp ratchet: ok (the baseline is not worse than the one of the base)")
		printCaveatMoves(stdout, base, pr)
		return 0
	}
	printCaveatMoves(stdout, base, pr)
	if !warn {
		fmt.Fprintln(stderr, "benchcmp ratchet: FAIL (the baseline of this change is worse than the one of the base)")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		fmt.Fprintln(stderr, "do not loosen the baseline in a change: see `go doc ./scripts/benchcmp` (the baseline is loosened by the user)")
		return 1
	}
	if gone := goneLanguages(base, pr); len(gone) > 0 {
		fmt.Fprintf(stderr, "benchcmp ratchet: FAIL (a language of the baseline of the base is gone from the baseline of this change, which a warning does not cover: %s)\n", strings.Join(gone, ", "))
		return 1
	}
	fmt.Fprintln(stdout, "benchcmp ratchet: WARN (the baseline of this change is worse than the one of the base; this change only changes the definition or the ground truth)")
	for _, s := range bad {
		fmt.Fprintln(stdout, s)
	}
	if rowsPath != "" {
		f, err := os.Open(rowsPath)
		if err != nil {
			fmt.Fprintln(stderr, "benchcmp ratchet:", err)
			return 1
		}
		defer f.Close()
		moved, err := movedRows(f, worseClasses(base, pr))
		if err != nil {
			fmt.Fprintln(stderr, "benchcmp ratchet:", err)
			return 1
		}
		fmt.Fprintln(stdout, "rows of the classes that moved (lang, fixture, id, source -> sink, class, uncertainty_kinds):")
		for _, s := range moved {
			fmt.Fprintln(stdout, "  "+s)
		}
	}
	fmt.Fprintln(stdout, "approve this change only if every moved row is explained in the pull request: see `go doc ./scripts/benchcmp`")
	return 0
}

// printCaveatMoves prints the languages whose match_caveat differs between the baseline of the base and the one of this change. It is not a failure.
func printCaveatMoves(w io.Writer, base, pr RatchetFile) {
	moved := changedCaveats(base, pr, nil)
	if len(moved) == 0 {
		return
	}
	fmt.Fprintln(w, "match_caveat moved from the baseline of the base (not judged here: the rows of this change keep it equal to the measurement):")
	for _, s := range moved {
		fmt.Fprintln(w, "  "+s)
	}
}
