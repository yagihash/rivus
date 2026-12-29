package report

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

func diffSite(symbol string, line int) taint.SiteRef {
	return taint.SiteRef{Symbol: symbol, Position: ir.Position{File: "a.go", Line: line, Column: 1}}
}

func diffFinding(category string, source, sink int) *taint.Finding {
	return &taint.Finding{Category: category, Source: diffSite("src", source), Sink: diffSite("sink", sink), Fingerprint: map[string]string{"path": "p"}}
}

func diffOf(old, cur []*taint.Finding) *Diff {
	rep := func(fs []*taint.Finding) *Report {
		return &Report{Findings: fs, Stats: taint.Stats{Converged: true}, Summary: Summary{IncompleteReasons: []string{}}}
	}
	return Compare(rep(old), rep(cur))
}

func TestDiffTellsCategoriesAtOnePlaceApart(t *testing.T) {
	d := diffOf([]*taint.Finding{diffFinding("sql", 1, 9), diffFinding("xss", 1, 9)}, []*taint.Finding{diffFinding("sql", 1, 9)})
	if d.Summary != (DiffSummary{Removed: 1, Unchanged: 1}) || len(d.Sinks) != 1 || d.Sinks[0].Category != "xss" {
		t.Errorf("%+v", d.Summary)
	}
}

func TestDiffSaysWhatOfAChangedFindingDiffers(t *testing.T) {
	for want, change := range map[string]func(*taint.Finding){
		"path":              func(f *taint.Finding) { f.Fingerprint = map[string]string{"path": "q"} },
		"notes":             func(f *taint.Finding) { f.Uncertainties = []*taint.Uncertainty{{Kind: "k"}} },
		"categories":        func(f *taint.Finding) { f.Categories = []string{"sql", "path_traversal"} },
		"labels":            func(f *taint.Finding) { f.Labels = []string{"x"} },
		"reachability":      func(f *taint.Finding) { f.Reachability = taint.ReachNotFromEntry },
		"dispatch":          func(f *taint.Finding) { f.DispatchWidened = 1 },
		"models":            func(f *taint.Finding) { f.Models = []taint.ModelRef{{Symbol: "m"}} },
		"guarded_by":        func(f *taint.Finding) { f.GuardedBy = []taint.SinkCheck{{Check: "c"}} },
		"conditional_nodes": func(f *taint.Finding) { f.ConditionalNodes = []taint.ConditionalNode{{Function: "f"}} },
		"shared_state":      func(f *taint.Finding) { f.SharedState = []taint.SharedState{{Readers: 1}} },
	} {
		cur := diffFinding("sql", 1, 9)
		change(cur)
		d := diffOf([]*taint.Finding{diffFinding("sql", 1, 9)}, []*taint.Finding{cur})
		if d.Summary != (DiffSummary{Changed: 1}) || !slices.Equal(d.Sinks[0].Changed[0].Differs, []string{want}) {
			t.Errorf("%s: %+v %+v", want, d.Summary, d.Sinks)
		}
	}
}

func TestDiffSaysThatTheNumberOfFindingsAtOnePlaceDiffers(t *testing.T) {
	d := diffOf([]*taint.Finding{diffFinding("sql", 1, 9), diffFinding("sql", 1, 9)}, []*taint.Finding{diffFinding("sql", 1, 9)})
	if d.Summary != (DiffSummary{Changed: 1}) || !slices.Equal(d.Sinks[0].Changed[0].Differs, []string{"count"}) {
		t.Errorf("%+v %+v", d.Summary, d.Sinks)
	}
}

// The source that represents merged parameter sources may be another one in the other result.
func TestDiffCountsOtherSources(t *testing.T) {
	merged := func(rep int, count int, others ...int) *taint.Finding {
		f := diffFinding("sql", rep, 9)
		for _, line := range others {
			f.OtherSources = append(f.OtherSources, taint.OtherSource{SiteRef: diffSite("src", line)})
		}
		f.OtherSourcesCount = count
		return f
	}
	d := diffOf([]*taint.Finding{merged(1, 1, 2)}, []*taint.Finding{merged(2, 1, 1)})
	if d.Summary != (DiffSummary{Unchanged: 2}) || len(d.Sinks) != 0 {
		t.Errorf("swapped representative: %+v %+v", d.Summary, d.Sinks)
	}
	// a source that the other result may only not name is marked
	d = diffOf([]*taint.Finding{merged(1, 1, 2)}, []*taint.Finding{merged(1, 1, 3)})
	if d.Summary != (DiffSummary{Removed: 1, Added: 1, Unchanged: 1}) || d.Sinks[0].Removed[0].MayBeUnlisted {
		t.Errorf("all named: %+v %+v", d.Summary, d.Sinks[0].Removed[0])
	}
	d = diffOf([]*taint.Finding{merged(1, 1, 2)}, []*taint.Finding{merged(1, 4, 3)})
	if !d.Sinks[0].Removed[0].MayBeUnlisted || d.Sinks[0].Added[0].MayBeUnlisted {
		t.Errorf("unnamed in NEW: %+v %+v", d.Sinks[0].Removed[0], d.Sinks[0].Added[0])
	}
	// only the number of unnamed sources differs: still a difference
	d = diffOf([]*taint.Finding{merged(1, 8, 2)}, []*taint.Finding{merged(1, 7, 2)})
	if len(d.Sinks) != 1 || d.Sinks[0].Unlisted.Old != 7 || d.Sinks[0].Unlisted.New != 6 || len(d.Warnings) != 1 {
		t.Errorf("unnamed counts: %+v %v", d.Sinks, d.Warnings)
	}
}

func TestDiffWarnsOfWhatElseDiffers(t *testing.T) {
	old := &Report{Rules: []string{"a", "b"}, Stats: taint.Stats{Converged: true}, Summary: Summary{IncompleteReasons: []string{}}}
	cur := &Report{Rules: []string{"a", "c"}, Stats: old.Stats, Summary: Summary{Incomplete: true, IncompleteReasons: []string{ReasonFuncTimeout},
		AccessPathDepth: &AccessPathDepth{Project: 1, Dependency: 1}}}
	got := Compare(old, cur).Warnings
	for i, want := range []string{"NEW result is incomplete (func_timeout)", `rule sets; only OLD: "b"; only NEW: "c"`, "access_path_depth"} {
		if i >= len(got) || !strings.Contains(got[i], want) {
			t.Fatalf("warning %d: want %q in %q", i, want, got)
		}
	}
	if len(got) != 3 {
		t.Errorf("%q", got)
	}
}

// -detail summary leaves out the snippets and the paths: that is not a change.
func TestDiffOfSummaryAgainstFull(t *testing.T) {
	note := func(snippet string) []*taint.Uncertainty {
		return []*taint.Uncertainty{{Kind: "k", Snippet: snippet}}
	}
	full, short := diffFinding("sql", 1, 9), diffFinding("sql", 1, 9)
	full.Uncertainties, short.Uncertainties = note("x := f()"), note("")
	full.Paths = []taint.Path{taint.NewPath([]taint.Step{{Desc: "d", Snippet: "s"}}, 0)}
	if d := diffOf([]*taint.Finding{full}, []*taint.Finding{short}); d.Summary != (DiffSummary{Unchanged: 1}) {
		t.Errorf("%+v %+v", d.Summary, d.Sinks)
	}
}

// What the two results were made with is said, one input at a time.
func TestDiffWarnsOfEachInput(t *testing.T) {
	for want, change := range map[string]func(*Report){
		"body_replaced_types":   func(r *Report) { r.Summary.BodyReplacedTypes = []BodyReplacedType{{Type: "p.T"}} },
		"body_replaced_ignored": func(r *Report) { r.Summary.BodyReplacedIgnored = 2 },
		"dependencies_not_read": func(r *Report) { r.Summary.DependenciesNotRead = []string{"example.com/dep"} },
		"tests_skipped":         func(r *Report) { r.Stats.TestsSkipped = &ir.TestsSkipped{Files: 1} },
		"outside_configuration": func(r *Report) { r.Summary.OutsideConfiguration = &OutsideConfiguration{Files: 1} },
		"skipped_dirs":          func(r *Report) { r.Summary.SkippedDirs = &SkippedDirs{Total: 1} },
		"modules_not_included": func(r *Report) {
			r.Summary.Unread = &Unread{ModulesNotIncluded: []ir.ModuleNotIncluded{{Dir: "sub"}}}
		},
		"skipped_languages": func(r *Report) { r.Summary.Unread = &Unread{SkippedLanguages: []SkippedLanguage{{Lang: "rust"}}} },
		"functions_skipped": func(r *Report) { r.Summary.FunctionsSkipped = &FunctionsSkipped{Functions: 1} },
	} {
		rep := func() *Report {
			return &Report{Stats: taint.Stats{Converged: true}, Summary: Summary{IncompleteReasons: []string{}}}
		}
		cur := rep()
		change(cur)
		if got := Compare(rep(), cur).Warnings; len(got) != 1 || !strings.Contains(got[0], "differ in "+want) {
			t.Errorf("%s: %q", want, got)
		}
	}
}
