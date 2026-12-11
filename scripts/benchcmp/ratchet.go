package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// The ratchet: scripts/bench/baselines/flow holds, for each language, the numbers of the rows of rows.tsv that must not get worse. A number that gets
// worse fails; a number that gets better fails too until the baseline is rewritten (benchcmp ratchet -update), so that the gain is kept.

// Baseline is the counts of a language: the main metric (silent_miss: an explicit flow that rivus misses without saying so) and the two that are
// guarded (false_positive, match). MatchCaveat has no worse side: a measured number that differs from it fails until it is updated (ratchet_caveat.go).
type Baseline struct {
	SilentMiss    int `json:"silent_miss"`
	FalsePositive int `json:"false_positive"`
	Match         int `json:"match"`
	MatchCaveat   int `json:"match_caveat"`
}

// RatchetFile is the content of a baseline of the flows (baselines/flow): the language to its counts.
type RatchetFile map[string]Baseline

// ReadRows counts the classes of the rows of a rows.tsv (the output of -tsv), per language.
func ReadRows(r io.Reader) (RatchetFile, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	out := RatchetFile{}
	classCol := -1
	for n := 1; sc.Scan(); n++ {
		cols := strings.Split(sc.Text(), "\t")
		if n == 1 {
			for i, c := range cols {
				if c == "class" {
					classCol = i
				}
			}
			if classCol < 0 || cols[0] != "lang" {
				return nil, errors.New("rows.tsv: the header has no lang and class columns")
			}
			continue
		}
		if len(cols) <= classCol {
			return nil, fmt.Errorf("rows.tsv:%d: too few columns", n)
		}
		b := out[cols[0]]
		switch cols[classCol] {
		case SilentMiss.String():
			b.SilentMiss++
		case FalsePositive.String():
			b.FalsePositive++
		case Match.String():
			b.Match++
		case MatchCaveat.String():
			b.MatchCaveat++
		}
		out[cols[0]] = b
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("rows.tsv has no rows")
	}
	return out, nil
}

// ReadBaseline reads a baseline of the flows; an unknown key is an error.
func ReadBaseline(r io.Reader) (RatchetFile, error) {
	var f RatchetFile
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	return f, nil
}

// WriteBaseline writes the file in a fixed form (sorted languages, a trailing newline): the same input gives the same bytes.
func WriteBaseline(w io.Writer, f RatchetFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

const updateHint = "to take the new numbers as the baseline: make bench-baseline (then commit scripts/bench/baselines/flow)"

func (f RatchetFile) counts() countSet {
	out := countSet{}
	for l, b := range f {
		out[l] = []countMetric{{"silent_miss", b.SilentMiss, false}, {"false_positive", b.FalsePositive, false}, {"match", b.Match, true}}
	}
	return out
}

// CheckRatchet compares the counts of now with the baseline. It returns the lines that make the check fail: a metric that got worse, a metric that
// got better while the baseline still holds the old number, a match_caveat that differs from the baseline, and a language that is on one side only.
func CheckRatchet(base, now RatchetFile) []string {
	return CheckRatchetLangs(base, now, nil)
}

// CheckRatchetLangs is CheckRatchet for the languages in langs only (see checkCountsLangs); with no langs it is CheckRatchet.
func CheckRatchetLangs(base, now RatchetFile, langs []string) []string {
	return append(checkCountsLangs(base.counts(), now.counts(), updateHint, langs), checkCaveats(base, now, langs)...)
}

// ratchetMain is `benchcmp ratchet -rows rows.tsv [-baseline FILE] [-update]`; it returns the exit code.
func ratchetMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ratchet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rows := fs.String("rows", "", "rows.tsv, the output of -tsv")
	basePath := fs.String("baseline", "scripts/bench/baselines/flow", "the baseline")
	update := fs.Bool("update", false, "write the counts of the rows into the baseline (the languages that are not in the rows are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -rows)")
	loosenPath := addLoosenFlag(fs)
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure (with -rows, the rows of the classes that moved are listed)")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them). Each must be measured and in the baseline")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 2
	}
	if langs != nil && (*update || *baseBaseline != "") {
		fmt.Fprintln(stderr, "benchcmp ratchet: -langs cannot be used with -update or -base")
		return 2
	}
	if *warn && *baseBaseline == "" {
		fmt.Fprintln(stderr, "benchcmp ratchet: -warn needs -base")
		return 2
	}
	if *baseBaseline != "" {
		if *update || (*rows != "" && !*warn) {
			fmt.Fprintln(stderr, "benchcmp ratchet: -base cannot be used with -update, or with -rows unless -warn is given")
			return 2
		}
		if err := useLoosen(*loosenPath, *basePath); err != nil {
			fmt.Fprintln(stderr, "benchcmp ratchet:", err)
			return 1
		}
		return baselineAgainstBaseMain(*baseBaseline, *basePath, *warn, *rows, stdout, stderr)
	}
	if *rows == "" {
		fmt.Fprintln(stderr, "usage: benchcmp ratchet -rows rows.tsv [-baseline FILE] [-update]\n       benchcmp ratchet -base BASE_BASELINE [-baseline FILE] [-warn [-rows rows.tsv]]")
		return 2
	}
	f, err := os.Open(*rows)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 1
	}
	now, err := ReadRows(f)
	f.Close()
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 1
	}
	var base RatchetFile
	if bf, err := openBaseline(*basePath); err == nil {
		base, err = ReadBaseline(bf)
		bf.Close()
		if err != nil {
			fmt.Fprintf(stderr, "benchcmp ratchet: %s: %v\n", *basePath, err)
			return 1
		}
	} else if !*update || !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "benchcmp ratchet:", err)
		return 1
	}
	if *update {
		merged := RatchetFile{}
		for l, b := range base {
			merged[l] = b
		}
		for l, b := range now {
			merged[l] = b
		}
		out, err := createBaseline(*basePath)
		if err == nil {
			err = WriteBaseline(out, merged)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			fmt.Fprintln(stderr, "benchcmp ratchet:", err)
			return 1
		}
		fmt.Fprintln(stdout, "benchcmp ratchet: wrote", *basePath)
		return 0
	}
	if bad := CheckRatchetLangs(base, now, langs); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp ratchet: FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	fmt.Fprintln(stdout, "benchcmp ratchet: ok (the same as the baseline)")
	return 0
}
