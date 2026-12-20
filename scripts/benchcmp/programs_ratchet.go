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

// The ratchet of the programs: scripts/bench/baselines/programs holds, for each language and each program of rivus-bench (programs/<lang>/<name>),
// the counts of programs.json (benchcmp programs -json) that must not get worse. It is the ratchet of the combos with the program in the place of the
// context: the flow rows of a program are judged as the rows of baselines/flow are (silent_miss, false_positive, match, and match_caveat that must equal the
// measurement), its calls rows as the calls of baselines/calls are (and extra), and the flow rows of type string measured with the default flags
// (flow_default) as the flow rows are. A control that shares its places with a row that flows (control_shared) is not judged. A count that gets worse fails,
// a count that gets better fails too until the baseline is rewritten (benchcmp programs-ratchet -update), and a pull request must not make the file
// worse than the one of its base (-base).

// ProgCallsBaseline is the guarded counts of the calls rows of a program.
type ProgCallsBaseline struct {
	SilentMiss     int `json:"silent_miss"`
	ImplicitNoEdge int `json:"implicit_no_edge"`
	Edge           int `json:"edge"`
	ImplicitEdge   int `json:"implicit_edge"`
	Extra          int `json:"extra"`
	// ExtraContext is the part of Extra that only the flow layer's context edges give (CallCounts.ExtraContext); Extra - ExtraContext is the extra edges of
	// the structure layer. It is guarded where the pointer is set, as Extra is, and so is Extra - ExtraContext (extra_structure), so that a rise of one layer is not hidden by a fall of the other;
	// a baseline from before it was added does not guard them.
	ExtraContext *int `json:"extra_context,omitempty"`
}

// ProgFlowBaseline is the guarded counts of the flow rows of a program: those of a combo, and control_ok (a control that rivus does not report). A
// control is not a flow that can be missed, but its precision is lost when an approximation reports it with a caveat (uncertain_false_positive), so
// a program guards how many controls are still reported as nothing: fewer fails, more fails until the baseline is rewritten, as match does.
type ProgFlowBaseline struct {
	Baseline
	ControlOK int `json:"control_ok"`
	// UncertainFalsePositive and UncertainMiss are guarded only where the pointer is set (the programs' baseline): a control reported with a caveat and a
	// flow that is reported only with a caveat of lost certainty. Fewer is better. The combos and the axes, which share this type, leave them out.
	UncertainFalsePositive *int `json:"uncertain_false_positive,omitempty"`
	UncertainMiss          *int `json:"uncertain_miss,omitempty"`
}

// ProgBaseline is a program of a language: the counts of its flow rows and calls rows (measured with -numeric-taint) and those of its flow rows of type
// string measured with the default flags (flow_default). A side is null when the program has none of it.
type ProgBaseline struct {
	Flow        *ProgFlowBaseline  `json:"flow,omitempty"`
	Calls       *ProgCallsBaseline `json:"calls,omitempty"`
	FlowDefault *ProgFlowBaseline  `json:"flow_default,omitempty"`
}

// ProgramsRatchetFile is the content of baselines/programs: language, then program.
type ProgramsRatchetFile map[string]map[string]ProgBaseline

// progRatchetSet is what differs between the ratchets that have the form of the programs': the programs themselves and the axes (axes_ratchet.go), which
// are counted per fixture in the same way. cmd is the subcommand of benchcmp, baseline the default path of the baseline, counts the name of the file that
// -json writes, noun what a key of a language is (programs, fixtures), read reads that file, defaultFlags says whether the set has the side of the
// default flags (the programs have; the axes and the codegen have only the flow rows with -numeric-taint), and calls whether the counts hold the calls rows
// (the programs and the codegen have).
type progRatchetSet struct {
	cmd, baseline, counts, noun string
	read                        func(io.Reader, bool) (progMeasured, error)
	defaultFlags, calls         bool
}

var programsSet = progRatchetSet{cmd: "programs-ratchet", baseline: "scripts/bench/baselines/programs", counts: "programs.json", noun: "programs", read: ReadProgCounts, defaultFlags: true, calls: true}

func (s progRatchetSet) updateHint(def bool) string {
	flags := ""
	if def {
		flags = "-default-flags "
	}
	return fmt.Sprintf("to take the new numbers as the baseline: benchcmp %s %s-counts %s -update (then commit %s)", s.cmd, flags, s.counts, s.baseline)
}

func progKey(lang, name, side string) string { return lang + "/" + name + " " + side }

func (f ProgramsRatchetFile) side(langs []string, fn func(key string, b ProgBaseline)) {
	for l, progs := range f {
		if langs != nil && !slices.Contains(langs, l) {
			continue
		}
		for n, b := range progs {
			fn(progKey(l, n, ""), b)
		}
	}
}

// counts flattens the file into guarded counts, one entry per language, program and side. With def, the side of the default flags only.
func (f ProgramsRatchetFile) counts(langs []string, def bool) countSet {
	out := countSet{}
	f.side(langs, func(key string, b ProgBaseline) {
		name := strings.TrimSuffix(key, " ")
		switch {
		case def && b.FlowDefault != nil:
			out[name+" "+sideFlowDefault] = b.FlowDefault.counts()
		case !def:
			if b.Flow != nil {
				out[name+" flow"] = b.Flow.counts()
			}
			if k := b.Calls; k != nil {
				out[name+" calls"] = metrics{{"silent_miss", k.SilentMiss, false}, {"implicit_no_edge", k.ImplicitNoEdge, false}, {"edge", k.Edge, true},
					{"implicit_edge", k.ImplicitEdge, true}, {"extra", k.Extra, false}}
				if k.ExtraContext != nil {
					// extra_structure is derived: see CallsBaseline.counts.
					out[name+" calls"] = append(out[name+" calls"], countMetric{"extra_context", *k.ExtraContext, false}, countMetric{"extra_structure", k.Extra - *k.ExtraContext, false})
				}
			}
		}
	})
	return out
}

func (f ProgramsRatchetFile) allCounts() countSet {
	out := f.counts(nil, false)
	maps.Copy(out, f.counts(nil, true))
	return out
}

// caveats returns match_caveat of every program that has flow rows (def: of the default flags), by the key of counts.
func (f ProgramsRatchetFile) caveats(langs []string, def bool) map[string]int {
	out := map[string]int{}
	f.side(langs, func(key string, b ProgBaseline) {
		name := strings.TrimSuffix(key, " ")
		if def && b.FlowDefault != nil {
			out[name+" "+sideFlowDefault] = b.FlowDefault.MatchCaveat
		} else if !def && b.Flow != nil {
			out[name+" flow"] = b.Flow.MatchCaveat
		}
	})
	return out
}

// has says whether the language has a count of the side in the file.
func (f ProgramsRatchetFile) has(lang string, def bool) bool {
	for _, b := range f[lang] {
		if def && b.FlowDefault != nil || !def && (b.Flow != nil || b.Calls != nil) {
			return true
		}
	}
	return false
}

// progMeasured is what the check reads of programs.json.
type progMeasured struct {
	File    ProgramsRatchetFile
	NoTruth []string
	Rows    map[string]int
	Lines   map[string]int
	Default bool
}

// counts are the guarded counts of the combos' ratchet, then control_ok.
func (b ProgFlowBaseline) counts() metrics {
	m := append(RatchetFile{"": b.Baseline}.counts()[""], countMetric{"control_ok", b.ControlOK, true})
	if b.UncertainFalsePositive != nil {
		m = append(m, countMetric{"uncertain_false_positive", *b.UncertainFalsePositive, false})
	}
	if b.UncertainMiss != nil {
		m = append(m, countMetric{"uncertain_miss", *b.UncertainMiss, false})
	}
	return m
}

// programFlowBaseline is flowBaseline with the two uncertain counts, which only the programs guard.
func programFlowBaseline(c *progFlowCounts) *ProgFlowBaseline {
	b := flowBaseline(c)
	ufp, um := c.Classes[UncertainFalsePositive.String()], c.Classes[UncertainMiss.String()]
	b.UncertainFalsePositive, b.UncertainMiss = &ufp, &um
	return b
}

func flowBaseline(c *progFlowCounts) *ProgFlowBaseline {
	return &ProgFlowBaseline{Baseline: Baseline{SilentMiss: c.Classes[SilentMiss.String()], FalsePositive: c.Classes[FalsePositive.String()], Match: c.Classes[Match.String()],
		MatchCaveat: c.Classes[MatchCaveat.String()]}, ControlOK: c.Classes[ControlOK.String()]}
}

// ReadProgCounts reads programs.json (the output of benchcmp programs -json). A measured language with no flow row, and (without def) with no calls row,
// is an error (nothing was measured). With def it reads a programs.json of the default flags (no calls, no -numeric-taint) and gives the side flow_default.
func ReadProgCounts(r io.Reader, def bool) (progMeasured, error) {
	var j progJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return progMeasured{}, err
	}
	switch {
	case def && j.Calls != nil:
		return progMeasured{}, errors.New("programs.json has calls: -default-flags reads the measurement of the default flags (benchcmp programs -default-flags)")
	case def && slices.Contains(j.RivusFlags, "-numeric-taint"):
		return progMeasured{}, errors.New("programs.json was measured with -numeric-taint: -default-flags reads the measurement of the default flags")
	case !def && j.Calls == nil:
		return progMeasured{}, errors.New("programs.json has no calls (benchcmp programs -calls=false): the ratchet of the programs guards them")
	}
	out := progMeasured{File: ProgramsRatchetFile{}, NoTruth: j.NoTruth, Rows: map[string]int{}, Lines: map[string]int{}, Default: def}
	for _, l := range j.Languages {
		fc := j.Flow[l]
		if fc == nil || fc.Total.Rows == 0 {
			return progMeasured{}, fmt.Errorf("programs.json: %s has no flow row", l)
		}
		progs := map[string]ProgBaseline{}
		for n, c := range fc.Programs {
			if def {
				progs[n] = ProgBaseline{FlowDefault: programFlowBaseline(c)}
			} else {
				progs[n] = ProgBaseline{Flow: programFlowBaseline(c)}
			}
		}
		out.Rows[l] = fc.Total.Rows
		if !def {
			cc := j.Calls[l]
			if cc == nil || cc.Total == nil || cc.Total.Lines == 0 {
				return progMeasured{}, fmt.Errorf("programs.json: %s has no line of the ground truth of the calls", l)
			}
			for n, k := range cc.Programs {
				b := progs[n]
				b.Calls = &ProgCallsBaseline{SilentMiss: k.SilentMiss, ImplicitNoEdge: k.ImplicitNoEdge, Edge: k.Edge, ImplicitEdge: k.ImplicitEdge, Extra: k.Extra, ExtraContext: &k.ExtraContext}
				progs[n] = b
			}
			out.Lines[l] = cc.Total.Lines
		}
		out.File[l] = progs
	}
	return out, nil
}

// ReadProgramsBaseline reads baselines/programs; an unknown key is an error (at every level).
func ReadProgramsBaseline(r io.Reader) (ProgramsRatchetFile, error) {
	var f ProgramsRatchetFile
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	for l, p := range f {
		if len(p) == 0 {
			return nil, fmt.Errorf("%s has no program", l)
		}
	}
	return f, nil
}

func readProgramsBaselineFile(path string) (ProgramsRatchetFile, error) {
	f, err := openBaseline(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := ReadProgramsBaseline(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// WriteProgramsBaseline writes the file in a fixed form (sorted keys, a trailing newline): the same input gives the same bytes.
func WriteProgramsBaseline(w io.Writer, f ProgramsRatchetFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

// mergeProgUpdate writes the measured counts into the baseline (-update): the side that was measured is rewritten whole for every language that was
// measured, and the other side is kept. A program left with no side is removed, and so is a language left with no program.
func mergeProgUpdate(merged ProgramsRatchetFile, now progMeasured) {
	for l, m := range now.File {
		kept := map[string]ProgBaseline{}
		for n, b := range merged[l] {
			if now.Default {
				b.FlowDefault = nil
			} else {
				b.Flow, b.Calls = nil, nil
			}
			if b.Flow != nil || b.Calls != nil || b.FlowDefault != nil {
				kept[n] = b
			}
		}
		for n, c := range m {
			x := kept[n]
			if now.Default {
				x.FlowDefault = c.FlowDefault
			} else {
				x.Flow, x.Calls = c.Flow, c.Calls
			}
			kept[n] = x
		}
		merged[l] = kept
	}
	for l, p := range merged {
		if len(p) == 0 {
			delete(merged, l)
		}
	}
}

// CheckProgramsRatchet compares the measured counts with the baseline, for the languages in langs only (all of them with no langs). It returns the
// lines that make the check fail: a count that got worse, one that got better while the baseline still holds the old number, a match_caveat that
// differs, a language or a program (or a side of one) that is on one side only. A language of langs with no ground truth of the programs (noTruth) that is
// not in the baseline is not a failure; one that has neither and was not measured is.
func CheckProgramsRatchet(base ProgramsRatchetFile, now progMeasured, langs []string) []string {
	return checkProgRatchet(programsSet, base, now, langs)
}

// checkProgRatchet is CheckProgramsRatchet for a set.
func checkProgRatchet(set progRatchetSet, base ProgramsRatchetFile, now progMeasured, langs []string) []string {
	var bad []string
	for _, l := range langs {
		_, inNow := now.File[l]
		if !base.has(l, now.Default) && !inNow && !slices.Contains(now.NoTruth, l) {
			bad = append(bad, fmt.Sprintf("%s: it is in -langs, but it is neither in the baseline nor measured", l))
		}
	}
	hint := set.updateHint(now.Default)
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

// programsRatchetMain is `benchcmp programs-ratchet -counts programs.json [-baseline FILE] [-langs L] [-default-flags] [-update]`, and
// `benchcmp programs-ratchet -base BASE_FILE [-baseline FILE] [-warn]`; it returns the exit code. A pass says which languages it compared, with their
// programs and rows.
func programsRatchetMain(args []string, stdout, stderr io.Writer) int {
	return progRatchetMain(programsSet, args, stdout, stderr)
}

// progRatchetMain is programsRatchetMain for a set.
func progRatchetMain(set progRatchetSet, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(set.cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", set.counts+", the output of benchcmp -json")
	basePath := fs.String("baseline", set.baseline, "the baseline")
	update := fs.Bool("update", false, "write the counts into the baseline (a measured language is written whole; the languages that are not measured are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -counts)")
	loosenPath := addLoosenFlag(fs)
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them)")
	def := new(bool)
	if set.defaultFlags {
		def = fs.Bool("default-flags", false, "-counts is a programs.json of the default flags (benchcmp programs -default-flags): check or update the side flow_default")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+":", err)
		return 2
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+":", msg)
		return 2
	}
	switch {
	case langs != nil && (*update || *baseBaseline != ""):
		return usage("-langs cannot be used with -update or -base")
	case *def && *baseBaseline != "":
		return usage("-default-flags cannot be used with -base (it reads every side)")
	case *warn && *baseBaseline == "":
		return usage("-warn needs -base")
	case *baseBaseline != "" && (*update || *countsPath != ""):
		return usage("-base cannot be used with -update or -counts")
	case *baseBaseline == "" && *countsPath == "":
		return usage("usage: benchcmp " + set.cmd + " -counts " + set.counts + " [-baseline FILE] [-langs L] [-update]\n       benchcmp " + set.cmd + " -base BASE_BASELINE [-baseline FILE] [-warn]")
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+":", err)
		return 1
	}
	if *baseBaseline != "" {
		if err := useLoosen(*loosenPath, *basePath); err != nil {
			return fail(err)
		}
		return progAgainstBaseMain(set, *baseBaseline, *basePath, *warn, stdout, stderr)
	}
	f, err := os.Open(*countsPath)
	if err != nil {
		return fail(err)
	}
	now, err := set.read(f, *def)
	f.Close()
	if err != nil {
		return fail(err)
	}
	if *update {
		merged := ProgramsRatchetFile{}
		if err := statBaseline(*basePath); err == nil {
			if merged, err = readProgramsBaselineFile(*basePath); err != nil {
				return fail(err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		mergeProgUpdate(merged, now)
		out, err := createBaseline(*basePath)
		if err == nil {
			err = WriteProgramsBaseline(out, merged)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "benchcmp "+set.cmd+": wrote", *basePath)
		return 0
	}
	base, err := readProgramsBaselineFile(*basePath)
	if err != nil {
		return fail(err)
	}
	if bad := checkProgRatchet(set, base, now, langs); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+": FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	var parts []string
	for _, l := range sortedKeys(now.File) {
		if now.Default {
			parts = append(parts, fmt.Sprintf("%s: %d %s, %d flow rows of type string", l, len(now.File[l]), set.noun, now.Rows[l]))
		} else {
			if set.calls {
				parts = append(parts, fmt.Sprintf("%s: %d %s, %d flow rows, %d calls lines", l, len(now.File[l]), set.noun, now.Rows[l], now.Lines[l]))
			} else {
				parts = append(parts, fmt.Sprintf("%s: %d %s, %d flow rows", l, len(now.File[l]), set.noun, now.Rows[l]))
			}
		}
	}
	for _, l := range now.NoTruth {
		parts = append(parts, fmt.Sprintf("%s: no ground truth of the %s in this rivus-bench (not measured)", l, set.noun))
	}
	what := "the same as the baseline"
	if now.Default {
		what += ", the default flags"
	}
	fmt.Fprintf(stdout, "benchcmp "+set.cmd+": ok (%s; %s)\n", what, strings.Join(parts, "; "))
	return 0
}

// goneExtraContext: a program whose calls row had extra_context in the base must keep it. A missing metric reads as 0, which is "better" for a
// lower-is-better count, so dropping the field would otherwise pass.
func goneExtraContext(base, pr ProgramsRatchetFile) []string {
	var bad []string
	for l, progs := range base {
		for n, b := range progs {
			p, ok := pr[l][n]
			if ok && b.Calls != nil && b.Calls.ExtraContext != nil && p.Calls != nil && p.Calls.ExtraContext == nil {
				bad = append(bad, fmt.Sprintf("%s/%s calls: extra_context is in the baseline of the base, but gone from the baseline of this change", l, n))
			}
		}
	}
	sort.Strings(bad)
	return bad
}

// programsAgainstBaseMain is the check of -base: the baseline of this change against the one of its base. With warn, a baseline that is worse is a
// warning (exit 0). A move of match_caveat is printed, not judged.
func progAgainstBaseMain(set progRatchetSet, basePath, prPath string, warn bool, stdout, stderr io.Writer) int {
	base, err := readProgramsBaselineFile(basePath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+":", err)
		return 1
	}
	pr, err := readProgramsBaselineFile(prPath)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp "+set.cmd+":", err)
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
	bad := checkCountsAgainstBase(base.allCounts(), pr.allCounts())
	bad = append(bad, goneExtraContext(base, pr)...)
	reportLoosen(stdout)
	switch {
	case len(bad) == 0:
		fmt.Fprintf(stdout, "benchcmp "+set.cmd+": ok (the baseline is not worse than the one of the base; %d languages)\n", len(pr))
		printMoved()
		return 0
	case warn:
		fmt.Fprintln(stdout, "benchcmp "+set.cmd+": WARN (the baseline of this change is worse than the one of the base; this change only changes the definition or the ground truth)")
		for _, s := range bad {
			fmt.Fprintln(stdout, s)
		}
		printMoved()
		fmt.Fprintln(stdout, "approve this change only if every moved count is explained in the pull request: see `go doc ./scripts/benchcmp`")
		return 0
	}
	printMoved()
	fmt.Fprintln(stderr, "benchcmp "+set.cmd+": FAIL (the baseline of this change is worse than the one of the base)")
	for _, s := range bad {
		fmt.Fprintln(stderr, s)
	}
	fmt.Fprintln(stderr, "do not loosen the baseline in a change: see `go doc ./scripts/benchcmp` (the baseline is loosened by the user)")
	return 1
}
