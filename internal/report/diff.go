package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// DiffSchemaVersion identifies the format of Diff.
const DiffSchemaVersion = "rivus.diff/1"

// Diff is what changed between the results of two analyses of the same code.
//
// A finding here is one source reaching one sink in one category: the representative of a finding and each of its
// other_sources count, so that a change of which source represents them is not a finding that went and one that came. A
// finding is the same in both when the category, the place of the source and the place of the sink are (taint.FlowID);
// site IDs, fingerprints of the path and notes are not part of that.
type Diff struct {
	SchemaVersion string `json:"schema_version"`
	// Warnings are why a difference may come from something other than the models: a result that is incomplete first.
	Warnings []string    `json:"warnings"`
	Summary  DiffSummary `json:"summary"`
	Work     DiffWork    `json:"work"`
	// Sinks are the sinks (by category) at which something differs.
	Sinks []*DiffSink `json:"sinks"`
}

// DiffSummary counts the findings (one source at one sink) that the results name.
type DiffSummary struct {
	Removed   int `json:"removed"`
	Added     int `json:"added"`
	Changed   int `json:"changed"`
	Unchanged int `json:"unchanged"`
}

// DiffWork is the work of the two analyses (stats). DurationMilli is a clock, for reference only.
type DiffWork struct {
	AddsTotal     DiffNumber `json:"adds_total"`
	Reanalyses    DiffNumber `json:"reanalyses"`
	SummaryElems  DiffNumber `json:"summary_elems"`
	DurationMilli DiffNumber `json:"duration_ms"`
}

// DiffNumber is a number of both results; Delta is New - Old.
type DiffNumber struct {
	Old   int64 `json:"old"`
	New   int64 `json:"new"`
	Delta int64 `json:"delta"`
}

func number(o, n int64) DiffNumber { return DiffNumber{Old: o, New: n, Delta: n - o} }

// DiffSink is one sink of one category and its sources.
type DiffSink struct {
	Category string        `json:"category,omitempty"`
	Sink     DiffPlace     `json:"sink"`
	Removed  []*DiffSource `json:"removed,omitempty"`
	Added    []*DiffSource `json:"added,omitempty"`
	Changed  []*DiffSource `json:"changed,omitempty"`
	// Remaining are the sources that reach the sink in both, the same way. With Changed, they are what is left.
	Remaining []*DiffSource `json:"remaining,omitempty"`
	// Unlisted is present when a result has more sources at this sink than it names (other_sources is a short list):
	// how many each has. Those are compared by number only.
	Unlisted *DiffUnlisted `json:"unlisted_sources,omitempty"`
}

// DiffPlace is a source or a sink.
type DiffPlace struct {
	Symbol   string      `json:"symbol"`
	Func     string      `json:"func"`
	Position ir.Position `json:"position"`
}

// DiffSource is a source of a sink.
type DiffSource struct {
	DiffPlace
	// Differs says what differs of a changed finding: "path", "notes", "labels", "categories", "reachability",
	// "dispatch", "models", or "count" alone: the number of findings at this source and sink differs (as for the
	// instances of a generic function), and nothing else is compared then.
	Differs []string `json:"differs,omitempty"`
	// MayBeUnlisted is set on a removed (or added) source when the other result has sources of the same symbol at the sink
	// that it does not name: it may be one of them, so it may not be gone (or new).
	MayBeUnlisted bool `json:"may_be_unlisted,omitempty"`
}

type diffKey struct{ category, sink string }

// diffGroup is what one result says of one sink of one category.
type diffGroup struct {
	sink taint.SiteRef
	// sources are the findings by the number of their flow (several when rows differ at one place).
	sources map[string][]diffEntry
	// unlisted counts the sources that are not named, by symbol (the other sources of a finding share its symbol).
	unlisted map[string]int
}

type diffEntry struct {
	source taint.SiteRef
	// brief is what a representative and an other source both say; full only a representative does.
	brief, full map[string][]string
}

func diffGroups(r *Report) map[diffKey]*diffGroup {
	out := map[diffKey]*diffGroup{}
	for _, f := range r.Findings {
		k := diffKey{f.Category, taint.PlaceID(f.Sink)}
		g := out[k]
		if g == nil {
			g = &diffGroup{sink: f.Sink, sources: map[string][]diffEntry{}, unlisted: map[string]int{}}
			out[k] = g
		}
		add := func(s taint.SiteRef, e diffEntry) {
			e.source = s
			id := taint.FlowID(s, f.Sink)
			g.sources[id] = append(g.sources[id], e)
		}
		add(f.Source, diffEntry{
			brief: brief(f.PathSteps, len(f.Uncertainties), f.DispatchWidened, f.DispatchCandidates, f.Reachability),
			full:  full(f),
		})
		for _, o := range f.OtherSources {
			add(o.SiteRef, diffEntry{brief: brief(o.PathSteps, o.Uncertainties, o.DispatchWidened, o.DispatchCandidates, o.Reachability)})
		}
		if n := f.OtherSourcesCount - len(f.OtherSources); n > 0 {
			g.unlisted[f.Source.Symbol] += n
		}
	}
	return out
}

func brief(steps, notes, widened, candidates int, reach string) map[string][]string {
	return map[string][]string{
		"path":         {fmt.Sprint(steps)},
		"notes":        {fmt.Sprint(notes)},
		"dispatch":     {fmt.Sprint(widened, candidates)},
		"reachability": {reach},
	}
}

func full(f *taint.Finding) map[string][]string {
	m := map[string][]string{
		"path":       {f.Fingerprint["path"]},
		"notes":      {canonical(f.Uncertainties), canonical(f.ReferenceNotes)},
		"labels":     {canonical(f.Labels)},
		"categories": {canonical(f.Categories)},
		"models":     {canonical(f.Models), canonical(f.GuardedBy), canonical(f.ConditionalNodes), canonical(f.SharedState)},
	}
	// a result of -detail summary has no paths
	if len(f.Paths) > 0 {
		m["steps"] = []string{canonical(f.Paths)}
	}
	return m
}

// canonical is v as JSON without the snippets (-detail summary leaves them out) and with the items of the top list
// sorted, so that two results that say the same are the same text.
func canonical(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	var x any
	if err := json.Unmarshal(b, &x); err != nil {
		return err.Error()
	}
	var strip func(any)
	strip = func(x any) {
		switch x := x.(type) {
		case map[string]any:
			delete(x, "snippet")
			for _, v := range x {
				strip(v)
			}
		case []any:
			for _, v := range x {
				strip(v)
			}
		}
	}
	strip(x)
	list, ok := x.([]any)
	if !ok {
		list = []any{x}
	}
	items := make([]string, len(list))
	for i, v := range list {
		b, err := json.Marshal(v)
		if err != nil {
			return err.Error()
		}
		items[i] = string(b)
	}
	sort.Strings(items)
	return strings.Join(items, "\n")
}

// differs names what the findings of one source at one sink say differently. An aspect is compared when every finding
// on both sides says it.
func differs(old, cur []diffEntry) []string {
	if len(old) != len(cur) {
		return []string{"count"}
	}
	found := map[string]bool{}
	compare := func(of func(diffEntry) map[string][]string) {
		all := append(slices.Clone(old), cur...)
		names := map[string]bool{}
		for _, e := range all {
			for name := range of(e) {
				names[name] = true
			}
		}
		for name := range names {
			if slices.ContainsFunc(all, func(e diffEntry) bool { _, ok := of(e)[name]; return !ok }) {
				continue
			}
			side := func(es []diffEntry) []string {
				var out []string
				for _, e := range es {
					out = append(out, strings.Join(of(e)[name], "\x00"))
				}
				sort.Strings(out)
				return out
			}
			if !slices.Equal(side(old), side(cur)) {
				if name == "steps" {
					name = "path"
				}
				found[name] = true
			}
		}
	}
	compare(func(e diffEntry) map[string][]string { return e.brief })
	compare(func(e diffEntry) map[string][]string { return e.full })
	var out []string
	for name := range found {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func place(s taint.SiteRef) DiffPlace {
	return DiffPlace{Symbol: s.Symbol, Func: s.Func, Position: s.Position}
}

// Compare is the difference from the result old to the result cur.
func Compare(old, cur *Report) *Diff {
	d := &Diff{SchemaVersion: DiffSchemaVersion, Warnings: diffWarnings(old, cur), Sinks: []*DiffSink{}}
	a, b := old.Stats, cur.Stats
	d.Work = DiffWork{
		AddsTotal:     number(a.AddsTotal, b.AddsTotal),
		Reanalyses:    number(int64(a.Reanalyses), int64(b.Reanalyses)),
		SummaryElems:  number(int64(a.SummaryElems), int64(b.SummaryElems)),
		DurationMilli: number(a.DurationMilli, b.DurationMilli),
	}
	before, after := diffGroups(old), diffGroups(cur)
	keys := map[diffKey]bool{}
	for k := range before {
		keys[k] = true
	}
	for k := range after {
		keys[k] = true
	}
	unnamed := 0
	for k := range keys {
		o, n := before[k], after[k]
		empty := &diffGroup{}
		if o == nil {
			o = empty
		}
		if n == nil {
			n = empty
		}
		s := &DiffSink{Category: k.category}
		if n != empty {
			s.Sink = place(n.sink)
		} else {
			s.Sink = place(o.sink)
		}
		// only is a source that one result names and the other does not.
		only := func(es []diffEntry, other *diffGroup) *DiffSource {
			return &DiffSource{DiffPlace: place(es[0].source), MayBeUnlisted: other.unlisted[es[0].source.Symbol] > 0}
		}
		for id, es := range o.sources {
			if _, ok := n.sources[id]; !ok {
				s.Removed = append(s.Removed, only(es, n))
			}
		}
		for id, es := range n.sources {
			was, ok := o.sources[id]
			if !ok {
				s.Added = append(s.Added, only(es, o))
				continue
			}
			src := &DiffSource{DiffPlace: place(es[0].source), Differs: differs(was, es)}
			if len(src.Differs) > 0 {
				s.Changed = append(s.Changed, src)
			} else {
				s.Remaining = append(s.Remaining, src)
			}
		}
		total := func(g *diffGroup) (t int) {
			for _, c := range g.unlisted {
				t += c
			}
			return t
		}
		ou, nu := total(o), total(n)
		if ou > 0 || nu > 0 {
			s.Unlisted = &DiffUnlisted{Old: ou, New: nu}
			unnamed++
		}
		d.Summary.Removed += len(s.Removed)
		d.Summary.Added += len(s.Added)
		d.Summary.Changed += len(s.Changed)
		d.Summary.Unchanged += len(s.Remaining)
		if len(s.Removed)+len(s.Added)+len(s.Changed) == 0 && ou == nu {
			continue
		}
		for _, l := range [][]*DiffSource{s.Removed, s.Added, s.Changed, s.Remaining} {
			sort.Slice(l, func(i, j int) bool { return lessPlace(l[i].DiffPlace, l[j].DiffPlace) })
		}
		d.Sinks = append(d.Sinks, s)
	}
	sort.Slice(d.Sinks, func(i, j int) bool {
		x, y := d.Sinks[i], d.Sinks[j]
		if x.Sink != y.Sink {
			return lessPlace(x.Sink, y.Sink)
		}
		return x.Category < y.Category
	})
	if unnamed > 0 {
		d.Warnings = append(d.Warnings, fmt.Sprintf("%d sink(s) have sources that a result counts and does not name (other_sources is a short list): those are compared by number only (unlisted_sources)", unnamed))
	}
	return d
}

// DiffUnlisted counts the sources at a sink that each result does not name.
type DiffUnlisted struct {
	Old int `json:"old"`
	New int `json:"new"`
}

func lessPlace(a, b DiffPlace) bool {
	if a.Position.File != b.Position.File {
		return a.Position.File < b.Position.File
	}
	if a.Position.Line != b.Position.Line {
		return a.Position.Line < b.Position.Line
	}
	if a.Position.Column != b.Position.Column {
		return a.Position.Column < b.Position.Column
	}
	return a.Symbol < b.Symbol
}
