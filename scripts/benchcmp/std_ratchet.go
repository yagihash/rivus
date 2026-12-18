package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
)

// The ratchet of the std functions: scripts/bench/baselines/std holds, for each language, kind and carry of stdlib/<lang> of rivus-bench, the counts of
// std.json (benchcmp std -json) that must not get worse: silent_miss and false_positive must not grow, match must not fall, and match_caveat must equal the
// measurement (as in baselines/flow). A carry is its own entry, so that a gain in one cannot hide a loss in another. A count that gets better fails until the
// baseline is rewritten (benchcmp std-ratchet -update), and a pull request must not make the file worse than the one of its base (-base).

// StdRatchetFile is the content of baselines/std: language, kind, carry.
type StdRatchetFile map[string]map[string]map[string]Baseline

// stdXssKindPrefix is put before the kind in the baseline for the counts of stdLangCounts.Xss.
const stdXssKindPrefix = "xss-"

const stdUpdateHint = "to take the new numbers as the baseline: benchcmp std-ratchet -counts std.json -update (then commit scripts/bench/baselines/std)"

func (f StdRatchetFile) each(langs []string, fn func(key string, b Baseline)) {
	for l, kinds := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		for k, carries := range kinds {
			for c, b := range carries {
				fn(l+"/"+k+" "+c, b)
			}
		}
	}
}

// counts flattens the file into guarded counts, one entry per language, kind and carry (key "go/strings whole").
func (f StdRatchetFile) counts(langs []string) countSet {
	out := countSet{}
	f.each(langs, func(key string, b Baseline) { out[key] = RatchetFile{"": b}.counts()[""] })
	return out
}

func (f StdRatchetFile) caveats(langs []string) map[string]int {
	out := map[string]int{}
	f.each(langs, func(key string, b Baseline) { out[key] = b.MatchCaveat })
	return out
}

// stdMeasured is what the check reads of std.json.
type stdMeasured struct {
	File    StdRatchetFile
	NoTruth []string
	Rows    map[string]int
}

// ReadStdCounts reads std.json (the output of benchcmp std -json). A measured language with no flow row is an error (nothing was measured).
func ReadStdCounts(r io.Reader) (stdMeasured, error) {
	var j stdJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return stdMeasured{}, err
	}
	out := stdMeasured{File: StdRatchetFile{}, NoTruth: j.NoTruth, Rows: map[string]int{}}
	for _, l := range j.Languages {
		lc := j.Flow[l]
		if lc == nil || lc.Total == nil || lc.Total.Total.Rows == 0 {
			return stdMeasured{}, fmt.Errorf("std.json: %s has no flow row", l)
		}
		kinds := map[string]map[string]Baseline{}
		for k, kc := range lc.Kinds {
			kinds[k] = map[string]Baseline{}
			for c, cc := range kc.Carries {
				kinds[k][c] = Baseline{SilentMiss: cc.Classes[SilentMiss.String()], FalsePositive: cc.Classes[FalsePositive.String()],
					Match: cc.Classes[Match.String()], MatchCaveat: cc.Classes[MatchCaveat.String()]}
			}
		}
		// the comparison with the xss judgement is guarded as kinds of their own (xss-<kind>), so that the entries of the other kinds do not change
		for k, kc := range lc.Xss {
			kinds[stdXssKindPrefix+k] = map[string]Baseline{}
			for c, cc := range kc.Carries {
				kinds[stdXssKindPrefix+k][c] = Baseline{SilentMiss: cc.Classes[SilentMiss.String()], FalsePositive: cc.Classes[FalsePositive.String()],
					Match: cc.Classes[Match.String()], MatchCaveat: cc.Classes[MatchCaveat.String()]}
			}
		}
		out.File[l] = kinds
		out.Rows[l] = lc.Total.Total.Rows
	}
	return out, nil
}

// ReadStdBaseline reads baselines/std; an unknown key is an error (at every level).
func ReadStdBaseline(r io.Reader) (StdRatchetFile, error) {
	var f StdRatchetFile
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	for l, k := range f {
		if len(k) == 0 {
			return nil, fmt.Errorf("%s has no kind", l)
		}
	}
	return f, nil
}

func readStdBaselineFile(path string) (StdRatchetFile, error) {
	f, err := openBaseline(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := ReadStdBaseline(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// WriteStdBaseline writes the file in a fixed form (sorted keys, a trailing newline).
func WriteStdBaseline(w io.Writer, f StdRatchetFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

// CheckStdRatchet compares the measured counts with the baseline, for the languages in langs only (all of them with no langs). A language of langs with no
// ground truth (noTruth) that is not in the baseline is not a failure; one that has neither and was not measured is.
func CheckStdRatchet(base StdRatchetFile, now stdMeasured, langs []string) []string {
	var bad []string
	for _, l := range langs {
		_, inNow := now.File[l]
		if _, inBase := base[l]; !inBase && !inNow && !slices.Contains(now.NoTruth, l) {
			bad = append(bad, fmt.Sprintf("%s: it is in -langs, but it is neither in the baseline nor measured", l))
		}
	}
	bad = append(bad, checkCounts(base.counts(langs), now.File.counts(nil), stdUpdateHint)...)
	b, n := base.caveats(langs), now.File.caveats(nil)
	var changed []string
	for k, v := range b {
		if w, ok := n[k]; ok && v != w {
			changed = append(changed, fmt.Sprintf("  %s: match_caveat %d -> %d (changed)", k, v, w))
		}
	}
	if len(changed) > 0 {
		sort.Strings(changed)
		bad = append(append(append(bad, caveatHead), changed...), stdUpdateHint)
	}
	return bad
}

// stdRatchetMain is `benchcmp std-ratchet -counts std.json [-baseline FILE] [-langs L] [-update]`, and `benchcmp std-ratchet -base BASE_FILE [-baseline FILE]
// [-warn]`; it returns the exit code.
func stdRatchetMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("std-ratchet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", "std.json, the output of benchcmp std -json")
	basePath := fs.String("baseline", "scripts/bench/baselines/std", "the baseline")
	update := fs.Bool("update", false, "write the counts into the baseline (a measured language is written whole; the languages that are not measured are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -counts)")
	loosenPath := addLoosenFlag(fs)
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp std-ratchet:", err)
		return 2
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "benchcmp std-ratchet:", msg)
		return 2
	}
	switch {
	case langs != nil && (*update || *baseBaseline != ""):
		return usage("-langs cannot be used with -update or -base")
	case *warn && *baseBaseline == "":
		return usage("-warn needs -base")
	case *baseBaseline != "" && (*update || *countsPath != ""):
		return usage("-base cannot be used with -update or -counts")
	case *baseBaseline == "" && *countsPath == "":
		return usage("usage: benchcmp std-ratchet -counts std.json [-baseline FILE] [-langs L] [-update]\n       benchcmp std-ratchet -base BASE_BASELINE [-baseline FILE] [-warn]")
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "benchcmp std-ratchet:", err)
		return 1
	}
	if *baseBaseline != "" {
		if err := useLoosen(*loosenPath, *basePath); err != nil {
			return fail(err)
		}
		base, err := readStdBaselineFile(*baseBaseline)
		if err != nil {
			return fail(err)
		}
		pr, err := readStdBaselineFile(*basePath)
		if err != nil {
			return fail(err)
		}
		bad := checkCountsAgainstBase(base.counts(nil), pr.counts(nil))
		reportLoosen(stdout)
		switch {
		case len(bad) == 0:
			fmt.Fprintf(stdout, "benchcmp std-ratchet: ok (the baseline is not worse than the one of the base; %d languages)\n", len(pr))
			return 0
		case *warn:
			fmt.Fprintln(stdout, "benchcmp std-ratchet: WARN (the baseline of this change is worse than the one of the base; this change only changes the definition or the ground truth)")
			for _, s := range bad {
				fmt.Fprintln(stdout, s)
			}
			return 0
		}
		fmt.Fprintln(stderr, "benchcmp std-ratchet: FAIL (the baseline of this change is worse than the one of the base)")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		fmt.Fprintln(stderr, "do not loosen the baseline in a change: see `go doc ./scripts/benchcmp` (the baseline is loosened by the user)")
		return 1
	}
	f, err := os.Open(*countsPath)
	if err != nil {
		return fail(err)
	}
	now, err := ReadStdCounts(f)
	f.Close()
	if err != nil {
		return fail(err)
	}
	if *update {
		merged := StdRatchetFile{}
		if err := statBaseline(*basePath); err == nil {
			if merged, err = readStdBaselineFile(*basePath); err != nil {
				return fail(err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		for l, k := range now.File {
			merged[l] = k
		}
		out, err := createBaseline(*basePath)
		if err == nil {
			err = WriteStdBaseline(out, merged)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "benchcmp std-ratchet: wrote", *basePath)
		return 0
	}
	base, err := readStdBaselineFile(*basePath)
	if err != nil {
		return fail(err)
	}
	if bad := CheckStdRatchet(base, now, langs); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp std-ratchet: FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	var parts []string
	for _, l := range sortedKeys(now.File) {
		parts = append(parts, fmt.Sprintf("%s: %d kinds, %d flow rows", l, len(now.File[l]), now.Rows[l]))
	}
	for _, l := range now.NoTruth {
		parts = append(parts, fmt.Sprintf("%s: no ground truth of the std functions in this rivus-bench (not measured)", l))
	}
	fmt.Fprintf(stdout, "benchcmp std-ratchet: ok (the same as the baseline; %s)\n", strings.Join(parts, "; "))
	return 0
}
