package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
)

// The ratchet of the combos (G16 手順 3): scripts/bench/baselines/combos holds, for each language and each context of the combos of rivus-bench,
// the counts of combos.json (benchcmp combos -json) that must not get worse. It is the ratchet of the rows (ratchet.go) and the one of the calls
// (calls_ratchet.go) per context: the flow rows of a context are judged as the rows of baselines/flow are (silent_miss, false_positive, match, control_ok, and
// match_caveat that must equal the measurement), the calls rows of a context as the calls of baselines/calls are, and extra (which has no context)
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

// ComboContextBaseline is a context of a language: the counts of its flow rows and of its calls rows (measured with -numeric-taint, as bench-flow), and
// those of its flow rows of type string measured with the default flags (flow_default: benchcmp combos -default-flags, as bench-flow-default; checked by
// combos-ratchet -default-flags). A side is null when the context has no row of it.
type ComboContextBaseline struct {
	Flow        *ProgFlowBaseline   `json:"flow,omitempty"`
	Calls       *ComboCallsBaseline `json:"calls,omitempty"`
	FlowDefault *ProgFlowBaseline   `json:"flow_default,omitempty"`
}

// ComboLangBaseline is a language of the file: extra (the edges of rivus that the ground truth of the combos does not have; they have no context) and
// the contexts.
type ComboLangBaseline struct {
	Extra int `json:"extra"`
	// ExtraContext is the part of Extra that only the flow layer's context edges give (CallCounts.ExtraContext): Extra - ExtraContext is the extra edges of the
	// structure layer. It is guarded where the pointer is set, as Extra is, and so is Extra - ExtraContext (extra_structure), so that a rise of one layer is not
	// hidden by a fall of the other; a baseline from before it was added does not guard them.
	ExtraContext *int                            `json:"extra_context,omitempty"`
	Contexts     map[string]ComboContextBaseline `json:"contexts"`
}

// CombosRatchetFile is the content of baselines/combos: the language to its counts.
type CombosRatchetFile map[string]ComboLangBaseline

// comboKey names an entry of the counts of the combos in the lines of the check: "go/call flow", "go/call calls", and "go calls" for extra.
func comboKey(lang, ctx, side string) string {
	if ctx == "" {
		return lang + " " + side
	}
	return lang + "/" + ctx + " " + side
}

// counts flattens the file into guarded counts, one entry per language and context and side (and one for the extra of a language). With langs, only
// those languages are read. def reads the side of the default flags (flow_default) only; without it, that side is left out (and a language that has
// no other side has no entry, not even its extra).
func (f CombosRatchetFile) counts(langs []string, def bool) countSet {
	out := countSet{}
	for l, b := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		if def {
			for ctx, c := range b.Contexts {
				if c.FlowDefault != nil {
					out[comboKey(l, ctx, sideFlowDefault)] = c.FlowDefault.counts()
				}
			}
			continue
		}
		if !b.has(false) {
			continue
		}
		out[comboKey(l, "", "calls")] = b.extraCounts()
		for ctx, c := range b.Contexts {
			if c.Flow != nil {
				out[comboKey(l, ctx, "flow")] = c.Flow.counts()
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

// extraCounts are the guarded counts of the extra edges of a language: extra, and where the file has it extra_context and the derived extra_structure.
func (b ComboLangBaseline) extraCounts() metrics {
	m := metrics{{"extra", b.Extra, false}}
	if b.ExtraContext != nil {
		m = append(m, countMetric{"extra_context", *b.ExtraContext, false}, countMetric{"extra_structure", b.Extra - *b.ExtraContext, false})
	}
	return m
}

// caveats returns match_caveat of every context that has flow rows (def: flow rows of the default flags), by the key of counts.
func (f CombosRatchetFile) caveats(langs []string, def bool) map[string]int {
	out := map[string]int{}
	for l, b := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		for ctx, c := range b.Contexts {
			if fl, side := c.flowSide(def); fl != nil {
				out[comboKey(l, ctx, side)] = fl.MatchCaveat
			}
		}
	}
	return out
}

// withRet adds the return direction ("<lang>:ret", rivus-bench v0.11.0) the one of the other module ("<lang>:xmod", v0.18.0) and the async one ("<lang>:async", v0.19.0) and the dyn one ("<lang>:dyn", v0.31.0) of every language of langs
// that has one in the baseline or in the measurement (counts or no_truth): -langs names languages, and a language is checked in every direction (a direction
// that has no ground truth in the checkout is said, not failed). nil stays nil.
func withRet(langs []string, base CombosRatchetFile, now comboMeasured) []string {
	if langs == nil {
		return nil
	}
	out := slices.Clone(langs)
	for _, l := range langs {
		for _, dir := range keyedDirs() {
			k := dirKey(l, dir)
			_, inNow := now.File[k]
			if base[k].has(now.Default) || inNow || slices.Contains(now.NoTruth, k) || slices.Contains(now.NoRows, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// comboMeasured is what the check reads of combos.json: the guarded counts, the languages that have no ground truth of the combos in the checkout
// (no_truth; they were not measured, and that is not a failure), and the rows of each measured language (for the line of a pass).
// Default: the counts were measured with the default flags (benchcmp combos -default-flags; File holds the side flow_default only), and NoRows names
// the languages that have no flow row of type string in the checkout (not measured, and that is not a failure while the baseline has none of them).
type comboMeasured struct {
	File    CombosRatchetFile
	NoTruth []string
	Rows    map[string]int
	Lines   map[string]int
	Default bool
	NoRows  []string
}

// comboFlowBaseline is the guarded counts of the flow rows of a context, from the classes of combos.json.
func comboFlowBaseline(classes map[string]int) *ProgFlowBaseline {
	return &ProgFlowBaseline{Baseline: Baseline{SilentMiss: classes[SilentMiss.String()], FalsePositive: classes[FalsePositive.String()], Match: classes[Match.String()],
		MatchCaveat: classes[MatchCaveat.String()]}, ControlOK: classes[ControlOK.String()]}
}

// ReadComboCounts reads combos.json (the output of benchcmp combos -json). It fails when the calls were not measured (-calls=false: the ratchet guards
// them), and when a measured language has no flow row or no line of the ground truth of the calls (nothing was measured).
// With def, it reads a combos.json of the default flags (readDefaultComboCounts).
func ReadComboCounts(r io.Reader, def bool) (comboMeasured, error) {
	var j comboJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return comboMeasured{}, err
	}
	if def {
		return readDefaultComboCounts(j)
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
		b := ComboLangBaseline{Extra: cc.Total.Extra, ExtraContext: &cc.Total.ExtraContext, Contexts: map[string]ComboContextBaseline{}}
		for ctx, c := range fc.Contexts {
			x := b.Contexts[ctx]
			x.Flow = comboFlowBaseline(c.Classes)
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

// ReadCombosBaseline reads baselines/combos; an unknown key is an error (at every level).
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
		// ProgFlowBaseline is shared with the programs, which alone guard the two uncertain counts.
		for c, x := range b.Contexts {
			for _, fl := range []*ProgFlowBaseline{x.Flow, x.FlowDefault} {
				if fl != nil && (fl.UncertainFalsePositive != nil || fl.UncertainMiss != nil) {
					return nil, fmt.Errorf("%s %s: the combos do not guard uncertain_false_positive and uncertain_miss", l, c)
				}
			}
		}
	}
	return f, nil
}

func readCombosBaselineFile(path string) (CombosRatchetFile, error) {
	f, err := openBaseline(path)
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

const combosUpdateHint = "to take the new numbers as the baseline: benchcmp combos-ratchet -counts combos.json -update (then commit scripts/bench/baselines/combos)"

// CheckCombosRatchet compares the measured counts with the baseline, for the languages in langs only (all of them with no langs; see checkCountsLangs).
// It returns the lines that make the check fail: a count that got worse, one that got better while the baseline still holds the old number, a
// match_caveat that differs, a language or a context (or a side of one) that is on one side only. A language of langs that has no ground truth of the
// combos (noTruth) and is not in the baseline is not a failure; one that has neither and was not measured is.
func CheckCombosRatchet(base CombosRatchetFile, now comboMeasured, langs []string) []string {
	return checkCombosRatchetDir(base, now, langs, "both")
}

// checkCombosRatchetDir is CheckCombosRatchet for a job that measures one direction (dir: arg, ret, xmod, async, dyn, nest; both is every one): with a direction other than arg, langs are
// read as that direction of each ("go" is "go:ret"), with arg the other directions are not added to them.
func checkCombosRatchetDir(base CombosRatchetFile, now comboMeasured, langs []string, dir string) []string {
	var bad []string
	switch {
	case slices.Contains(keyedDirs(), dir) && langs != nil:
		langs = slices.Clone(langs)
		for i, l := range langs {
			langs[i] = dirKey(l, dir)
		}
	case dir != dirArg:
		langs = withRet(langs, base, now)
	}
	for _, l := range langs {
		inBase := base[l].has(now.Default)
		_, inNow := now.File[l]
		if !inBase && !inNow && !slices.Contains(now.NoTruth, l) && !slices.Contains(now.NoRows, l) {
			bad = append(bad, fmt.Sprintf("%s: it is in -langs, but it is neither in the baseline nor measured", l))
		}
	}
	hint := combosUpdateHint
	if now.Default {
		hint = combosDefaultUpdateHint
	}
	bad = append(bad, checkCounts(base.counts(langs, now.Default), now.File.counts(nil, now.Default), hint)...)
	b, n := base.caveats(langs, now.Default), now.File.caveats(nil, now.Default)
	var changed []string
	for k, v := range b {
		if w, ok := n[k]; ok && v != w {
			changed = append(changed, fmt.Sprintf("  %s: match_caveat %d -> %d (changed)", k, v, w))
		}
	}
	if len(changed) > 0 {
		sort.Strings(changed)
		bad = append(append(append(bad, caveatHead), changed...), hint)
	}
	return bad
}

// CheckCombosBaselineAgainstBase: a pull request must not make baselines/combos worse than the one of its base; see checkCountsAgainstBase. A context
// (or a side of one) of the base that is gone fails.
func CheckCombosBaselineAgainstBase(base, pr CombosRatchetFile) []string {
	bad := checkCountsAgainstBase(base.allCounts(), pr.allCounts())
	// A missing metric reads as 0, which is "better" for a lower-is-better count, so dropping extra_context would pass: a language of the base that had it keeps it.
	for l, b := range base {
		if p, ok := pr[l]; ok && b.ExtraContext != nil && p.ExtraContext == nil {
			bad = append(bad, fmt.Sprintf("%s calls: extra_context is in the baseline of the base, but gone from the baseline of this change", l))
		}
	}
	sort.Strings(bad)
	return bad
}

// combosRatchetMain is `benchcmp combos-ratchet -counts combos.json [-baseline FILE] [-langs L] [-default-flags] [-update]`, and
// `benchcmp combos-ratchet -base BASE_FILE [-baseline FILE] [-warn]`; it returns the exit code. A pass says which languages it compared, with their
// contexts and rows.
func combosRatchetMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("combos-ratchet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", "combos.json, the output of benchcmp combos -json")
	basePath := fs.String("baseline", "scripts/bench/baselines/combos", "the baseline")
	update := fs.Bool("update", false, "write the counts into the baseline (a measured language is written whole; the languages that are not measured are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -counts)")
	loosenPath := addLoosenFlag(fs)
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure")
	dirFlag := fs.String("dir", "both", "with -langs: check only this direction of them (arg, ret, xmod, async, dyn, nest, try or both; the job that measured only that direction)")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them)")
	def := fs.Bool("default-flags", false, "-counts is a combos.json of the default flags (benchcmp combos -default-flags): check or update the side flow_default")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 2
	}
	if _, err := parseComboDirs(*dirFlag); err != nil {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 2
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", msg)
		return 2
	}
	switch {
	case *dirFlag != "both" && langs == nil:
		return usage("-dir needs -langs")
	case langs != nil && (*update || *baseBaseline != ""):
		return usage("-langs cannot be used with -update or -base")
	case *def && *baseBaseline != "":
		return usage("-default-flags cannot be used with -base (it reads every side)")
	case *warn && *baseBaseline == "":
		return usage("-warn needs -base")
	case *baseBaseline != "" && (*update || *countsPath != ""):
		return usage("-base cannot be used with -update or -counts")
	case *baseBaseline == "" && *countsPath == "":
		return usage("usage: benchcmp combos-ratchet -counts combos.json [-baseline FILE] [-langs L] [-default-flags] [-update]\n       benchcmp combos-ratchet -base BASE_BASELINE [-baseline FILE] [-warn]")
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet:", err)
		return 1
	}
	if *baseBaseline != "" {
		if err := useLoosen(*loosenPath, *basePath); err != nil {
			return fail(err)
		}
		return combosAgainstBaseMain(*baseBaseline, *basePath, *warn, stdout, stderr)
	}
	f, err := os.Open(*countsPath)
	if err != nil {
		return fail(err)
	}
	now, err := ReadComboCounts(f, *def)
	f.Close()
	if err != nil {
		return fail(err)
	}
	if *update {
		merged := CombosRatchetFile{}
		if err := statBaseline(*basePath); err == nil {
			if merged, err = readCombosBaselineFile(*basePath); err != nil {
				return fail(err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		mergeComboUpdate(merged, now)
		out, err := createBaseline(*basePath)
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
	if bad := checkCombosRatchetDir(base, now, langs, *dirFlag); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp combos-ratchet: FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	var parts []string
	for _, l := range sortedKeys(now.File) {
		if now.Default {
			parts = append(parts, fmt.Sprintf("%s: %d contexts, %d flow rows of type string", l, len(now.File[l].Contexts), now.Rows[l]))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %d contexts, %d flow rows, %d calls lines", l, len(now.File[l].Contexts), now.Rows[l], now.Lines[l]))
		}
	}
	for _, l := range now.NoTruth {
		parts = append(parts, fmt.Sprintf("%s: no ground truth of the combos in this rivus-bench (not measured)", l))
	}
	for _, l := range now.NoRows {
		parts = append(parts, fmt.Sprintf("%s: no row of type string in the combos of this rivus-bench (not measured)", l))
	}
	what := "the same as the baseline"
	if now.Default {
		what += ", the default flags"
	}
	fmt.Fprintf(stdout, "benchcmp combos-ratchet: ok (%s; %s)\n", what, strings.Join(parts, "; "))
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
	b, p := base.caveats(nil, false), pr.caveats(nil, false)
	maps.Copy(b, base.caveats(nil, true))
	maps.Copy(p, pr.caveats(nil, true))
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
	reportLoosen(stdout)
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
		fmt.Fprintln(stdout, "approve this change only if every moved count is explained in the pull request: see `go doc ./scripts/benchcmp`")
		return 0
	}
	printMoved()
	fmt.Fprintln(stderr, "benchcmp combos-ratchet: FAIL (the baseline of this change is worse than the one of the base)")
	for _, s := range bad {
		fmt.Fprintln(stderr, s)
	}
	fmt.Fprintln(stderr, "do not loosen the baseline in a change: see `go doc ./scripts/benchcmp` (the baseline is loosened by the user)")
	return 1
}
