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
// site IDs, fingerprints of the path and notes are not part of that. What names a file by its URI (Dart) and is not
// written the same in both is compared again without the directory of the project (ir.ProjectRoot), so that results of
// the project in two places can be compared. The directory is found in each result by itself, from the sites of its
// findings, so it may be found in one only: what is written the same is the same without it.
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
	// how many each has. Those are compared by number only, for each symbol.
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
	// "dispatch", "models", "guarded_by",
	// "conditional_nodes", "shared_state", or "count" alone: the number of findings at this source and sink differs (as for the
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
	// root is the directory of the project of the result (projectRoot).
	root ir.ProjectRoot
}

type diffEntry struct {
	source taint.SiteRef
	// brief is what a representative and an other source both say; full only a representative does. full is without the
	// directory of the project, written is the same as the result has it.
	brief, full, written map[string][]string
}

// projectRoot is ir.ProjectRootOf for a result: the sites and the steps of its findings name the functions.
func projectRoot(r *Report) ir.ProjectRoot {
	var at []ir.NameAt
	var files []string
	add := func(fn string, p ir.Position) {
		at = append(at, ir.NameAt{ID: fn, File: p.File})
		files = append(files, p.File)
	}
	for _, f := range r.Findings {
		add(f.Source.Func, f.Source.Position)
		add(f.Sink.Func, f.Sink.Position)
		for _, o := range f.OtherSources {
			add(o.Func, o.Position)
		}
		for _, p := range f.Paths {
			for _, s := range p.StepList() {
				add(s.Func, s.Position)
			}
		}
	}
	return ir.ProjectRootAt(at, files)
}

func diffGroups(r *Report) map[diffKey]*diffGroup {
	root := projectRoot(r)
	out := map[diffKey]*diffGroup{}
	for _, f := range r.Findings {
		k := diffKey{f.Category, taint.PlaceID(f.Sink)}
		g := out[k]
		if g == nil {
			g = &diffGroup{sink: f.Sink, root: root, sources: map[string][]diffEntry{}, unlisted: map[string]int{}}
			out[k] = g
		}
		add := func(s taint.SiteRef, e diffEntry) {
			e.source = s
			id := taint.FlowID(s, f.Sink)
			g.sources[id] = append(g.sources[id], e)
		}
		add(f.Source, diffEntry{
			brief:   brief(f.PathSteps, len(f.Uncertainties), f.DispatchWidened, f.DispatchCandidates, f.Reachability),
			full:    full(f, root),
			written: full(f, ""),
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

func full(f *taint.Finding, root ir.ProjectRoot) map[string][]string {
	of := func(v any) string { return canonical(v, root) }
	m := map[string][]string{
		"path":              {f.Fingerprint["path"]},
		"notes":             {of(f.Uncertainties), of(f.ReferenceNotes)},
		"labels":            {of(f.Labels)},
		"categories":        {of(f.Categories)},
		"models":            {of(f.Models)},
		"guarded_by":        {of(f.GuardedBy)},
		"conditional_nodes": {of(f.ConditionalNodes)},
		"shared_state":      {of(f.SharedState)},
	}
	// a result of -detail summary has no paths
	if len(f.Paths) > 0 {
		m["steps"] = []string{of(f.Paths)}
	}
	return m
}

// canonical is v as JSON without the snippets (-detail summary leaves them out) and with the items of the top list
// sorted and the directory of the project taken out of its strings, so that two results that say the same are the same
// text.
func canonical(v any, root ir.ProjectRoot) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	var x any
	if err := json.Unmarshal(b, &x); err != nil {
		return err.Error()
	}
	var strip func(any) any
	strip = func(x any) any {
		switch x := x.(type) {
		case string:
			return root.Relative(x)
		case map[string]any:
			delete(x, "snippet")
			for k, v := range x {
				x[k] = strip(v)
			}
		case []any:
			for i, v := range x {
				x[i] = strip(v)
			}
		}
		return x
	}
	x = strip(x)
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
	// An aspect differs when it does both as of gives it and as the result writes it (written).
	compare := func(of, written func(diffEntry) map[string][]string) {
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
			side := func(es []diffEntry, of func(diffEntry) map[string][]string) []string {
				var out []string
				for _, e := range es {
					out = append(out, strings.Join(of(e)[name], "\x00"))
				}
				sort.Strings(out)
				return out
			}
			if !slices.Equal(side(old, of), side(cur, of)) && !slices.Equal(side(old, written), side(cur, written)) {
				if name == "steps" {
					name = "path"
				}
				found[name] = true
			}
		}
	}
	brief := func(e diffEntry) map[string][]string { return e.brief }
	compare(brief, brief)
	compare(func(e diffEntry) map[string][]string { return e.full }, func(e diffEntry) map[string][]string { return e.written })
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
		only := func(es []diffEntry, own, other *diffGroup) *DiffSource {
			symbol := es[0].source.Symbol
			return &DiffSource{DiffPlace: place(es[0].source), MayBeUnlisted: other.mayNotName(symbol, own.root.Relative(symbol))}
		}
		for id, es := range o.sources {
			if _, ok := n.sources[id]; !ok {
				s.Removed = append(s.Removed, only(es, o, n))
			}
		}
		for id, es := range n.sources {
			was, ok := o.sources[id]
			if !ok {
				s.Added = append(s.Added, only(es, n, o))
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
			s.Unlisted = &DiffUnlisted{Old: ou, New: nu, Symbols: unlistedDiffers(o, n)}
			unnamed++
		}
		d.Summary.Removed += len(s.Removed)
		d.Summary.Added += len(s.Added)
		d.Summary.Changed += len(s.Changed)
		d.Summary.Unchanged += len(s.Remaining)
		if len(s.Removed)+len(s.Added)+len(s.Changed) == 0 && (s.Unlisted == nil || len(s.Unlisted.Symbols) == 0) {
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
		d.Warnings = append(d.Warnings, fmt.Sprintf("%d sink(s) have sources that a result counts and does not name (other_sources is a short list): those are compared by number only, for each symbol (unlisted_sources)", unnamed))
	}
	return d
}

// DiffUnlisted counts the sources at a sink that each result does not name.
type DiffUnlisted struct {
	Old int `json:"old"`
	New int `json:"new"`
	// Symbols are the symbols whose count differs (Old and New count all symbols, and can be equal then).
	Symbols []DiffUnlistedSymbol `json:"symbols,omitempty"`
}

// DiffUnlistedSymbol counts the unnamed sources of one symbol.
type DiffUnlistedSymbol struct {
	Symbol string `json:"symbol"`
	Old    int    `json:"old"`
	New    int    `json:"new"`
}

// mayNotName says that the result counts sources of the symbol at the sink that it does not name. relative is the symbol
// without the directory of the project of the result that names it.
func (g *diffGroup) mayNotName(symbol, relative string) bool {
	if g.unlisted[symbol] > 0 {
		return true
	}
	for s := range g.unlisted {
		if g.root.Relative(s) == relative {
			return true
		}
	}
	return false
}

// unlistedDiffers pairs the unnamed counts of old and cur by the symbol as it is written, and what is left by the symbol
// without the directory of the project.
func unlistedDiffers(old, cur *diffGroup) (out []DiffUnlistedSymbol) {
	left := map[string]*DiffUnlistedSymbol{}
	rest := func(g, other *diffGroup, add func(*DiffUnlistedSymbol, int)) {
		for symbol, n := range g.unlisted {
			if _, ok := other.unlisted[symbol]; ok {
				continue
			}
			name := g.root.Relative(symbol)
			if left[name] == nil {
				left[name] = &DiffUnlistedSymbol{}
			}
			left[name].Symbol = symbol
			add(left[name], n)
		}
	}
	rest(old, cur, func(s *DiffUnlistedSymbol, n int) { s.Old += n })
	rest(cur, old, func(s *DiffUnlistedSymbol, n int) { s.New += n })
	for symbol, o := range old.unlisted {
		if n, ok := cur.unlisted[symbol]; ok && o != n {
			out = append(out, DiffUnlistedSymbol{Symbol: symbol, Old: o, New: n})
		}
	}
	for _, s := range left {
		if s.Old != s.New {
			out = append(out, *s)
		}
	}
	slices.SortFunc(out, func(a, b DiffUnlistedSymbol) int { return strings.Compare(a.Symbol, b.Symbol) })
	return out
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
