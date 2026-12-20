package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// The ratchet of the calls: scripts/bench/baselines/calls holds, for each language, the counts of calls.json (benchcmp calls -json) that must not get
// worse. It is built like the one of the flows (ratchet.go): a count that gets worse fails, a count that gets better fails too until the baseline is
// rewritten (benchcmp calls-ratchet -update), and a pull request must not make the file worse than the one of its base (-base).

// CallsBaseline is the guarded counts of the calls of a language. silent_miss (a call that rivus loses without a word) is the main one;
// implicit_no_edge (an implicit call that has neither an edge nor an uncertainty) is its twin for the calls the runtime makes; edge and implicit_edge are the calls that rivus has.
// static_silent_miss and static_edge are the same two for the lines that were read from the source ("derived": "static").
// extra is the edges of rivus that the ground truth does not have (to a function of the fixture, from a place of the fixture): fewer is better, guarded
// like silent_miss. It is rivus's own surplus: a gap on the side of the ground truth was ruled out for Dart (#922), and a difference of the position
// convention is not counted (#943).
// uncertain (and static_uncertain), extra_unprobed and lines are not here: they are read in calls-summary.md and never judged (a call that moves from silent_miss to
// uncertain is seen as silent_miss going down; extra_unprobed is an edge to a constructor that the ground truth cannot hold (it has no probe), so it says
// nothing about rivus; lines follows the ground truth, not rivus).
type CallsBaseline struct {
	SilentMiss     int `json:"silent_miss"`
	ImplicitNoEdge int `json:"implicit_no_edge"`
	Edge           int `json:"edge"`
	ImplicitEdge   int `json:"implicit_edge"`
	// The lines of the ground truth with "derived": "static" (rivus-bench v0.5.0): static_silent_miss is guarded like silent_miss, static_edge like edge.
	// static_uncertain is read only, as uncertain is.
	StaticEdge       int `json:"static_edge"`
	StaticSilentMiss int `json:"static_silent_miss"`

	// Extra is guarded from guardExtra on (it needs the static counts: the metrics are compared by position); a baseline from before it was added does
	// not guard it, and a change that adds it must not fail on it.
	Extra int

	// ExtraContext is the part of Extra that only the flow layer's context edges give (see CallCounts.ExtraContext): Extra - ExtraContext is the extra edges
	// of the structure layer. It is guarded like Extra, from guardExtraContext on, and so is Extra - ExtraContext (extra_structure, which counts() derives),
	// so that a rise of one layer is not hidden by a fall of the other; a baseline from before it was added does not guard them.
	ExtraContext int

	// guard says which of the counts above the baseline has (read from the file, or measured). The levels build on each other, so a baseline that has
	// extra but no static counts cannot be made.
	guard callsGuard
}

// callsGuard is how many of the later counts a baseline has: each level has those of the one before it.
type callsGuard int

const (
	guardNone         callsGuard = iota // the four counts only
	guardStatic                         // + static_edge and static_silent_miss; a baseline without them does not guard them
	guardExtra                          // + extra
	guardExtraContext                   // + extra_context (and extra_structure, derived)
)

func (b CallsBaseline) hasStatic() bool       { return b.guard >= guardStatic }
func (b CallsBaseline) hasExtra() bool        { return b.guard >= guardExtra }
func (b CallsBaseline) hasExtraContext() bool { return b.guard >= guardExtraContext }

// UnmarshalJSON reads a language of the file, strictly (an unknown key is an error), and remembers how far its counts go (the guard level).
func (b *CallsBaseline) UnmarshalJSON(data []byte) error {
	var raw struct {
		SilentMiss       int  `json:"silent_miss"`
		ImplicitNoEdge   int  `json:"implicit_no_edge"`
		Edge             int  `json:"edge"`
		ImplicitEdge     int  `json:"implicit_edge"`
		StaticEdge       *int `json:"static_edge"`
		StaticSilentMiss *int `json:"static_silent_miss"`
		Extra            *int `json:"extra"`
		ExtraContext     *int `json:"extra_context"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	if (raw.StaticEdge == nil) != (raw.StaticSilentMiss == nil) {
		return errors.New("static_edge and static_silent_miss go together")
	}
	if raw.Extra != nil && raw.StaticEdge == nil {
		return errors.New("extra needs static_edge and static_silent_miss")
	}
	if raw.ExtraContext != nil && raw.Extra == nil {
		return errors.New("extra_context needs extra")
	}
	*b = CallsBaseline{SilentMiss: raw.SilentMiss, ImplicitNoEdge: raw.ImplicitNoEdge, Edge: raw.Edge, ImplicitEdge: raw.ImplicitEdge}
	if raw.StaticEdge != nil {
		b.StaticEdge, b.StaticSilentMiss, b.guard = *raw.StaticEdge, *raw.StaticSilentMiss, guardStatic
	}
	if raw.Extra != nil {
		b.Extra, b.guard = *raw.Extra, guardExtra
	}
	if raw.ExtraContext != nil {
		b.ExtraContext, b.guard = *raw.ExtraContext, guardExtraContext
	}
	return nil
}

// MarshalJSON writes the static counts only when the language has them (hasStatic), so that a language that was kept without them by -update does not
// get "static_edge": 0 written for it.
func (b CallsBaseline) MarshalJSON() ([]byte, error) {
	type head struct {
		SilentMiss     int `json:"silent_miss"`
		ImplicitNoEdge int `json:"implicit_no_edge"`
		Edge           int `json:"edge"`
		ImplicitEdge   int `json:"implicit_edge"`
	}
	h := head{b.SilentMiss, b.ImplicitNoEdge, b.Edge, b.ImplicitEdge}
	switch {
	case b.hasExtraContext():
		return json.Marshal(struct {
			head
			StaticEdge       int `json:"static_edge"`
			StaticSilentMiss int `json:"static_silent_miss"`
			Extra            int `json:"extra"`
			ExtraContext     int `json:"extra_context"`
		}{h, b.StaticEdge, b.StaticSilentMiss, b.Extra, b.ExtraContext})
	case b.hasExtra():
		return json.Marshal(struct {
			head
			StaticEdge       int `json:"static_edge"`
			StaticSilentMiss int `json:"static_silent_miss"`
			Extra            int `json:"extra"`
		}{h, b.StaticEdge, b.StaticSilentMiss, b.Extra})
	case b.hasStatic():
		return json.Marshal(struct {
			head
			StaticEdge       int `json:"static_edge"`
			StaticSilentMiss int `json:"static_silent_miss"`
		}{h, b.StaticEdge, b.StaticSilentMiss})
	}
	return json.Marshal(h)
}

// CallsRatchetFile is the content of baselines/calls: the language to its counts.
type CallsRatchetFile map[string]CallsBaseline

func (f CallsRatchetFile) counts() countSet {
	out := countSet{}
	for l, b := range f {
		m := []countMetric{{"silent_miss", b.SilentMiss, false}, {"implicit_no_edge", b.ImplicitNoEdge, false}, {"edge", b.Edge, true}, {"implicit_edge", b.ImplicitEdge, true}}
		// The static counts come last, and only when the file has them: both sides are compared over the metrics of the older side (see checkCounts),
		// so a baseline without them does not guard them. A side that has no static count but whose other side has them reads them as 0.
		if b.hasStatic() {
			m = append(m, countMetric{"static_silent_miss", b.StaticSilentMiss, false}, countMetric{"static_edge", b.StaticEdge, true})
		}
		// extra comes after them, and only when the file has it.
		if b.hasExtra() {
			m = append(m, countMetric{"extra", b.Extra, false})
		}
		if b.hasExtraContext() {
			// extra_structure is derived (the file does not have it): without it a rise of the structure layer that a fall of extra_context
			// pays for would leave extra the same and be read as an extra_context that got better.
			m = append(m, countMetric{"extra_context", b.ExtraContext, false}, countMetric{"extra_structure", b.Extra - b.ExtraContext, false})
		}
		out[l] = m
	}
	return out
}

// ReadCallCounts reads calls.json (the output of benchcmp calls -json). It returns the guarded counts, and the number of the lines of the ground truth
// of each language (which the check prints, so that a check that compared nothing is seen). A language with no line fails: nothing was measured.
func ReadCallCounts(r io.Reader) (CallsRatchetFile, map[string]int, error) {
	var in map[string]CallCounts
	if err := json.NewDecoder(r).Decode(&in); err != nil {
		return nil, nil, err
	}
	if len(in) == 0 {
		return nil, nil, errors.New("calls.json has no language")
	}
	out := CallsRatchetFile{}
	lines := map[string]int{}
	for l, c := range in {
		if c.Lines == 0 {
			return nil, nil, fmt.Errorf("calls.json: %s has no line of the ground truth", l)
		}
		out[l] = CallsBaseline{SilentMiss: c.SilentMiss, ImplicitNoEdge: c.ImplicitNoEdge, Edge: c.Edge, ImplicitEdge: c.ImplicitEdge,
			StaticEdge: c.StaticEdge, StaticSilentMiss: c.StaticSilentMiss, Extra: c.Extra, ExtraContext: c.ExtraContext, guard: guardExtraContext}
		lines[l] = c.Lines
	}
	return out, lines, nil
}

// ReadCallsBaseline reads baselines/calls; an unknown key is an error.
func ReadCallsBaseline(r io.Reader) (CallsRatchetFile, error) {
	var f CallsRatchetFile
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	return f, nil
}

// WriteCallsBaseline writes the file in a fixed form (sorted languages, a trailing newline).
func WriteCallsBaseline(w io.Writer, f CallsRatchetFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

const callsUpdateHint = "to take the new numbers as the baseline: benchcmp calls-ratchet -counts calls.json -update (then commit scripts/bench/baselines/calls)"

// CheckCallsRatchet compares the counts of now with the baseline; see checkCounts.
func CheckCallsRatchet(base, now CallsRatchetFile) []string {
	return CheckCallsRatchetLangs(base, now, nil)
}

// CheckCallsRatchetLangs is CheckCallsRatchet for the languages in langs only (see checkCountsLangs).
func CheckCallsRatchetLangs(base, now CallsRatchetFile, langs []string) []string {
	return checkCountsLangs(base.counts(), now.counts(), callsUpdateHint, langs)
}

// CheckCallsBaselineAgainstBase: a pull request must not make baselines/calls worse than the one of its base; see checkCountsAgainstBase.
func CheckCallsBaselineAgainstBase(base, pr CallsRatchetFile) []string {
	bad := checkCountsAgainstBase(base.counts(), pr.counts())
	// A language whose static counts are 0 passes the comparison above as 0 -> 0 even when this change drops the two fields, and the static counts
	// would not be guarded any more: a field of the base must stay.
	for _, l := range base.counts().langs() {
		if p, ok := pr[l]; ok && base[l].hasStatic() && !p.hasStatic() {
			bad = append(bad, fmt.Sprintf("%s: static_edge and static_silent_miss are in the baseline of the base, but gone from the baseline of this change", l))
		}
	}
	// The same for extra: a language whose extra is 0 passes as 0 -> 0 when the field is dropped.
	for _, l := range base.counts().langs() {
		if p, ok := pr[l]; ok && base[l].hasExtra() && !p.hasExtra() {
			bad = append(bad, fmt.Sprintf("%s: extra is in the baseline of the base, but gone from the baseline of this change", l))
		}
		if p, ok := pr[l]; ok && base[l].hasExtraContext() && !p.hasExtraContext() {
			bad = append(bad, fmt.Sprintf("%s: extra_context is in the baseline of the base, but gone from the baseline of this change", l))
		}
	}
	return bad
}

func readCallsBaselineFile(path string) (CallsRatchetFile, error) {
	f, err := openBaseline(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := ReadCallsBaseline(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// callsRatchetMain is `benchcmp calls-ratchet -counts calls.json [-baseline FILE] [-update]`, and `benchcmp calls-ratchet -base BASE_FILE [-baseline FILE]`;
// it returns the exit code. A pass says which languages it compared and how many lines of the ground truth each had.
func callsRatchetMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("calls-ratchet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	countsPath := fs.String("counts", "", "calls.json, the output of benchcmp calls -json")
	basePath := fs.String("baseline", "scripts/bench/baselines/calls", "the baseline")
	update := fs.Bool("update", false, "write the counts into the baseline (the languages that are not in calls.json are kept)")
	baseBaseline := fs.String("base", "", "the baseline of the base of the pull request: check that -baseline is not worse than it (no -counts)")
	loosenPath := addLoosenFlag(fs)
	warn := fs.Bool("warn", false, "with -base: a baseline that is worse is a warning, not a failure")
	langsFlag := fs.String("langs", "", "check only these languages (comma-separated; a job that measures a subset of them). Each must be measured and in the baseline")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	langs, err := parseRatchetLangs(*langsFlag)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp calls-ratchet:", err)
		return 2
	}
	if langs != nil && (*update || *baseBaseline != "") {
		fmt.Fprintln(stderr, "benchcmp calls-ratchet: -langs cannot be used with -update or -base")
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "benchcmp calls-ratchet:", err)
		return 1
	}
	if *warn && *baseBaseline == "" {
		fmt.Fprintln(stderr, "benchcmp calls-ratchet: -warn needs -base")
		return 2
	}
	if *baseBaseline != "" {
		if *update || *countsPath != "" {
			fmt.Fprintln(stderr, "benchcmp calls-ratchet: -base cannot be used with -update or -counts")
			return 2
		}
		if err := useLoosen(*loosenPath, *basePath); err != nil {
			return fail(err)
		}
		base, err := readCallsBaselineFile(*baseBaseline)
		if err != nil {
			return fail(err)
		}
		pr, err := readCallsBaselineFile(*basePath)
		if err != nil {
			return fail(err)
		}
		bad := CheckCallsBaselineAgainstBase(base, pr)
		reportLoosen(stdout)
		if len(bad) > 0 && *warn {
			fmt.Fprintln(stdout, "benchcmp calls-ratchet: WARN (the baseline of this change is worse than the one of the base; this change only changes the definition or the ground truth)")
			for _, s := range bad {
				fmt.Fprintln(stdout, s)
			}
			fmt.Fprintln(stdout, "approve this change only if every moved count is explained in the pull request: see `go doc ./scripts/benchcmp`")
			return 0
		} else if len(bad) > 0 {
			fmt.Fprintln(stderr, "benchcmp calls-ratchet: FAIL (the baseline of this change is worse than the one of the base)")
			for _, s := range bad {
				fmt.Fprintln(stderr, s)
			}
			fmt.Fprintln(stderr, "do not loosen the baseline in a change: see `go doc ./scripts/benchcmp` (the baseline is loosened by the user)")
			return 1
		}
		fmt.Fprintf(stdout, "benchcmp calls-ratchet: ok (the baseline is not worse than the one of the base; %d languages)\n", len(pr))
		return 0
	}
	if *countsPath == "" {
		fmt.Fprintln(stderr, "usage: benchcmp calls-ratchet -counts calls.json [-baseline FILE] [-update]\n       benchcmp calls-ratchet -base BASE_BASELINE [-baseline FILE]")
		return 2
	}
	f, err := os.Open(*countsPath)
	if err != nil {
		return fail(err)
	}
	now, lines, err := ReadCallCounts(f)
	f.Close()
	if err != nil {
		return fail(err)
	}
	var base CallsRatchetFile
	if *update {
		if err := statBaseline(*basePath); err == nil {
			if base, err = readCallsBaselineFile(*basePath); err != nil {
				return fail(err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		merged := CallsRatchetFile{}
		for l, b := range base {
			merged[l] = b
		}
		for l, b := range now {
			merged[l] = b
		}
		out, err := createBaseline(*basePath)
		if err == nil {
			err = WriteCallsBaseline(out, merged)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "benchcmp calls-ratchet: wrote", *basePath)
		return 0
	}
	if base, err = readCallsBaselineFile(*basePath); err != nil {
		return fail(err)
	}
	if bad := CheckCallsRatchetLangs(base, now, langs); len(bad) > 0 {
		fmt.Fprintln(stderr, "benchcmp calls-ratchet: FAIL")
		for _, s := range bad {
			fmt.Fprintln(stderr, s)
		}
		return 1
	}
	var names []string
	for l := range lines {
		names = append(names, l)
	}
	sort.Strings(names)
	var parts []string
	for _, l := range names {
		parts = append(parts, fmt.Sprintf("%s: %d lines", l, lines[l]))
	}
	fmt.Fprintf(stdout, "benchcmp calls-ratchet: ok (the same as the baseline; %s)\n", strings.Join(parts, ", "))
	return 0
}
