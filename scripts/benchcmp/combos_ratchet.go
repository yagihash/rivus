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

// The ratchet of the combos (G16 手順 3): scripts/bench/combos-baseline.json holds, for each language and each context of the combos of rivus-bench,
// the counts of combos.json (benchcmp combos -json) that must not get worse. It is the ratchet of the rows (ratchet.go) and the one of the calls
// (calls_ratchet.go) per context: the flow rows of a context are judged as the rows of baseline.json are (silent_miss, false_positive, match, and
// match_caveat that must equal the measurement), the calls rows of a context as the calls of calls-baseline.json are, and extra (which has no context)
// once per language. A count that gets worse fails, a count that gets better fails too until the baseline is rewritten (benchcmp combos-ratchet -update),
// and a pull request must not make the file worse than the one of its base (-base).

// ComboCallsBaseline is the guarded counts of the calls rows of a context: those of CallsBaseline but extra, which is counted for the language only.
type ComboCallsBaseline struct {
	SilentMiss       int `json:"silent_miss"`
	ImplicitNoEdge   int `json:"implicit_no_edge"`
	Edge             int `json:"edge"`
	ImplicitEdge     int `json:"implicit_edge"`
	StaticSilentMiss int `json:"static_silent_miss"`
	StaticEdge       int `json:"static_edge"`
}

// ComboContextBaseline is a context of a language: the counts of its flow rows and of its calls rows. A side is null when the context has no row of it.
type ComboContextBaseline struct {
	Flow  *Baseline           `json:"flow,omitempty"`
	Calls *ComboCallsBaseline `json:"calls,omitempty"`
}

// ComboLangBaseline is a language of the file: extra (the edges of rivus that the ground truth of the combos does not have; they have no context) and
// the contexts.
type ComboLangBaseline struct {
	Extra    int                             `json:"extra"`
	Contexts map[string]ComboContextBaseline `json:"contexts"`
}

// CombosRatchetFile is the content of combos-baseline.json: the language to its counts.
type CombosRatchetFile map[string]ComboLangBaseline

// comboKey names an entry of the counts of the combos in the lines of the check: "go/call flow", "go/call calls", and "go calls" for extra.
func comboKey(lang, ctx, side string) string {
	if ctx == "" {
		return lang + " " + side
	}
	return lang + "/" + ctx + " " + side
}

// counts flattens the file into guarded counts, one entry per language and context and side (and one for the extra of a language). With langs, only
// those languages are read.
func (f CombosRatchetFile) counts(langs []string) countSet {
	out := countSet{}
	for l, b := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		out[comboKey(l, "", "calls")] = metrics{{"extra", b.Extra, false}}
		for ctx, c := range b.Contexts {
			if c.Flow != nil {
				out[comboKey(l, ctx, "flow")] = RatchetFile{"": *c.Flow}.counts()[""]
			}
			if c.Calls != nil {
				k := c.Calls
				out[comboKey(l, ctx, "calls")] = metrics{{"silent_miss", k.SilentMiss, false}, {"implicit_no_edge", k.ImplicitNoEdge, false}, {"edge", k.Edge, true},
					{"implicit_edge", k.ImplicitEdge, true}, {"static_silent_miss", k.StaticSilentMiss, false}, {"static_edge", k.StaticEdge, true}}
			}
		}
	}
	return out
}

// caveats returns match_caveat of every context that has flow rows, by the key of counts.
func (f CombosRatchetFile) caveats(langs []string) map[string]int {
	out := map[string]int{}
	for l, b := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		for ctx, c := range b.Contexts {
			if c.Flow != nil {
				out[comboKey(l, ctx, "flow")] = c.Flow.MatchCaveat
			}
		}
	}
	return out
}

// comboMeasured is what the check reads of combos.json: the guarded counts, the languages that have no ground truth of the combos in the checkout
// (no_truth; they were not measured, and that is not a failure), and the rows of each measured language (for the line of a pass).
type comboMeasured struct {
	File    CombosRatchetFile
	NoTruth []string
	Rows    map[string]int
	Lines   map[string]int
}

// ReadComboCounts reads combos.json (the output of benchcmp combos -json). It fails when the calls were not measured (-calls=false: the ratchet guards
// them), and when a measured language has no flow row or no line of the ground truth of the calls (nothing was measured).
func ReadComboCounts(r io.Reader) (comboMeasured, error) {
	var j comboJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return comboMeasured{}, err
	}
	if j.Calls == nil {
		return comboMeasured{}, errors.New("combos.json has no calls (benchcmp combos -calls=false): the ratchet of the combos guards them")
	}
	out := comboMeasured{File: CombosRatchetFile{}, NoTruth: j.NoTruth, Rows: map[string]int{}, Lines: map[string]int{}}
	for _, l := range j.Languages {
		fc, cc := j.Flow[l], j.Calls[l]
		if fc == nil || fc.Rows == 0 {
			return comboMeasured{}, fmt.Errorf("combos.json: %s has no flow row", l)
		}
		if cc == nil || cc.Total == nil || cc.Total.Lines == 0 {
			return comboMeasured{}, fmt.Errorf("combos.json: %s has no line of the ground truth of the calls", l)
		}
		b := ComboLangBaseline{Extra: cc.Total.Extra, Contexts: map[string]ComboContextBaseline{}}
		for ctx, c := range fc.Contexts {
			x := b.Contexts[ctx]
			x.Flow = &Baseline{SilentMiss: c.Classes[SilentMiss.String()], FalsePositive: c.Classes[FalsePositive.String()], Match: c.Classes[Match.String()],
				MatchCaveat: c.Classes[MatchCaveat.String()]}
			b.Contexts[ctx] = x
		}
		for ctx, c := range cc.Contexts {
			x := b.Contexts[ctx]
			x.Calls = &ComboCallsBaseline{SilentMiss: c.SilentMiss, ImplicitNoEdge: c.ImplicitNoEdge, Edge: c.Edge, ImplicitEdge: c.ImplicitEdge,
				StaticSilentMiss: c.StaticSilentMiss, StaticEdge: c.StaticEdge}
			b.Contexts[ctx] = x
		}
		out.File[l] = b
		out.Rows[l] = fc.Rows
		out.Lines[l] = cc.Total.Lines
	}
	return out, nil
}

// ReadCombosBaseline reads combos-baseline.json; an unknown key is an error (at every level).
func ReadCombosBaseline(r io.Reader) (CombosRatchetFile, error) {
	var f CombosRatchetFile
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	for l, b := range f {
		if len(b.Contexts) == 0 {
			return nil, fmt.Errorf("%s has no context", l)
		}
	}
	return f, nil
}

func readCombosBaselineFile(path string) (CombosRatchetFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := ReadCombosBaseline(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// WriteCombosBaseline writes the file in a fixed form (sorted keys, a trailing newline): the same input gives the same bytes.
func WriteCombosBaseline(w io.Writer, f CombosRatchetFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

const combosUpdateHint = "to take the new numbers as the baseline: benchcmp combos-ratchet -counts combos.json -update (then commit scripts/bench/combos-baseline.json)"

// CheckCombosRatchet compares the measured counts with the baseline, for the languages in langs only (all of them with no langs; see checkCountsLangs).
// It returns the lines that make the check fail: a count that got worse, one that got better while the baseline still holds the old number, a
// match_caveat that differs, a language or a context (or a side of one) that is on one side only. A language of langs that has no ground truth of the
// combos (noTruth) and is not in the baseline is not a failure; one that has neither and was not measured is.
func CheckCombosRatchet(base CombosRatchetFile, now comboMeasured, langs []string) []string {
	var bad []string
	if langs != nil {
		for _, l := range langs {
			_, inBase := base[l]
			_, inNow := now.File[l]
			if !inBase && !inNow && !slices.Contains(now.NoTruth, l) {
				bad = append(bad, fmt.Sprintf("%s: it is in -langs, but it is neither in the baseline nor measured", l))
			}
		}
	}
	bad = append(bad, checkCounts(base.counts(langs), now.File.counts(nil), combosUpdateHint)...)
	b, n := base.caveats(langs), now.File.caveats(nil)
	var changed []string
	for k, v := range b {
		if w, ok := n[k]; ok && v != w {
			changed = append(changed, fmt.Sprintf("  %s: match_caveat %d -> %d (changed)", k, v, w))
		}
	}
	if len(changed) > 0 {
		sort.Strings(changed)
		bad = append(append(append(bad, caveatHead), changed...), combosUpdateHint)
	}
	return bad
}

// CheckCombosBaselineAgainstBase: a pull request must not make combos-baseline.json worse than the one of its base; see checkCountsAgainstBase. A context
// (or a side of one) of the base that is gone fails.
func CheckCombosBaselineAgainstBase(base, pr CombosRatchetFile) []string {
	return checkCountsAgainstBase(base.counts(nil), pr.counts(nil))
}

// combosRatchetMain is `benchcmp combos-ratchet -counts combos.json [-baseline FILE] [-langs L] [-update]`, and
// `benchcmp combos-ratchet -base BASE_FILE [-baseline FILE] [-warn]`; it returns the exit code. A pass says which languages it compared, with their
// contexts and rows.
func combosRatchetMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("combos-ratchet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", "combos.json, the output of benchcmp combos -json")
	basePath := fs.String("baseline", "scripts/bench/combos-baseline.json", "the baseline")
	update := fs.Bool("update", false, "write the counts into the baseline (a measured language is written whole; the languages that are not measured are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -counts)")
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 2
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", msg)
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
		return usage("usage: benchcmp combos-ratchet -counts combos.json [-baseline FILE] [-langs L] [-update]\n       benchcmp combos-ratchet -base BASE_BASELINE [-baseline FILE] [-warn]")
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 1
	}
	if *baseBaseline != "" {
		return combosAgainstBaseMain(*baseBaseline, *basePath, *warn, stdout, stderr)
	}
	f, err := os.Open(*countsPath)
	if err != nil {
		return fail(err)
	}
	now, err := ReadComboCounts(f)
	f.Close()
	if err != nil {
		return fail(err)
	}
	if *update {
		merged := CombosRatchetFile{}
		if _, err := os.Stat(*basePath); err == nil {
			if merged, err = readCombosBaselineFile(*basePath); err != nil {
				return fail(err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		for l, b := range now.File {
			merged[l] = b
		}
		out, err := os.Create(*basePath)
		if err == nil {
			err = WriteCombosBaseline(out, merged)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "benchcmp combos-ratchet: wrote", *basePath)
		return 0
	}
	base, err := readCombosBaselineFile(*basePath)
	if err != nil {
		return fail(err)
	}
	if bad := CheckCombosRatchet(base, now, langs); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet: FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	var parts []string
	for _, l := range sortedKeys(now.File) {
		parts = append(parts, fmt.Sprintf("%s: %d contexts, %d flow rows, %d calls lines", l, len(now.File[l].Contexts), now.Rows[l], now.Lines[l]))
	}
	for _, l := range now.NoTruth {
		parts = append(parts, fmt.Sprintf("%s: no ground truth of the combos in this rivus-bench (not measured)", l))
	}
	fmt.Fprintf(stdout, "benchcmp combos-ratchet: ok (the same as the baseline; %s)\n", strings.Join(parts, "; "))
	return 0
}

// combosAgainstBaseMain is the check of -base: the baseline of this change against the one of its base. With warn, a baseline that is worse is a
// warning (exit 0). A move of match_caveat is printed, not judged (as for the rows: the check against the measurement keeps it equal to it).
func combosAgainstBaseMain(basePath, prPath string, warn bool, stdout, stderr io.Writer) int {
	base, err := readCombosBaselineFile(basePath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 1
	}
	pr, err := readCombosBaselineFile(prPath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 1
	}
	b, p := base.caveats(nil), pr.caveats(nil)
	var moved []string
	for k, v := range b {
		if w, ok := p[k]; ok && v != w {
			moved = append(moved, fmt.Sprintf("  %s: match_caveat %d -> %d (changed)", k, v, w))
		}
	}
	sort.Strings(moved)
	printMoved := func() {
		if len(moved) > 0 {
			fmt.Fprintln(stdout, "match_caveat moved from the baseline of the base (not judged here: the check against the measurement keeps it equal to it):")
			for _, s := range moved {
				fmt.Fprintln(stdout, s)
			}
		}
	}
	bad := CheckCombosBaselineAgainstBase(base, pr)
	switch {
	case len(bad) == 0:
		fmt.Fprintf(stdout, "benchcmp combos-ratchet: ok (the baseline is not worse than the one of the base; %d languages)\n", len(pr))
		printMoved()
		return 0
	case warn:
		fmt.Fprintln(stdout, "benchcmp combos-ratchet: WARN (the baseline of this change is worse than the one of the base; this change only changes the definition or the ground truth)")
		for _, s := range bad {
			fmt.Fprintln(stdout, s)
		}
		printMoved()
		fmt.Fprintln(stdout, "approve this change only if every moved count is explained in the pull request: see scripts/benchcmp/README.md")
		return 0
	}
	printMoved()
	fmt.Fprintln(stderr, "benchcmp combos-ratchet: FAIL (the baseline of this change is worse than the one of the base)")
	for _, s := range bad {
		fmt.Fprintln(stderr, s)
	}
	fmt.Fprintln(stderr, "do not loosen the baseline in a change: see scripts/benchcmp/README.md (the baseline is loosened by the user)")
	return 1
}
