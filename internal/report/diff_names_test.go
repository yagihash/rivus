package report

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// Two findings at one sink whose unnamed sources move by one in opposite directions keep the total.
func TestDiffComparesUnnamedSourcesForEachSymbol(t *testing.T) {
	of := func(symbol string, line, unnamed int) *taint.Finding {
		f := diffFinding("sql", line, 9)
		f.Source.Symbol, f.OtherSourcesCount = symbol, unnamed
		return f
	}
	d := diffOf([]*taint.Finding{of("a", 1, 3), of("b", 2, 3)}, []*taint.Finding{of("a", 1, 2), of("b", 2, 4)})
	want := []DiffUnlistedSymbol{{Symbol: "a", Old: 3, New: 2}, {Symbol: "b", Old: 3, New: 4}}
	if len(d.Sinks) != 1 || !slices.Equal(d.Sinks[0].Unlisted.Symbols, want) || d.Sinks[0].Unlisted.Old != 6 || d.Sinks[0].Unlisted.New != 6 {
		t.Fatalf("%+v", d.Sinks)
	}
	if d := diffOf([]*taint.Finding{of("a", 1, 3), of("b", 2, 3)}, []*taint.Finding{of("b", 2, 3), of("a", 1, 3)}); len(d.Sinks) != 0 {
		t.Errorf("the same counts: %+v", d.Sinks[0].Unlisted)
	}
}

// A symbol that names a file of the project by its URI is the same name wherever the project is; another file is another.
func TestDiffNamesUnnamedSourcesWithoutTheProjectDirectory(t *testing.T) {
	of := func(dir, file string) *taint.Finding {
		f := diffFinding("sql", 1, 9)
		f.Source.Func, f.Source.Symbol = "file:///"+dir+"/a.go#f", "file:///"+dir+"/"+file+"#src"
		f.OtherSourcesCount = 1
		return f
	}
	if d := diffOf([]*taint.Finding{of("one", "a.go")}, []*taint.Finding{of("two/three", "a.go")}); len(d.Sinks) != 0 {
		t.Errorf("another directory: %+v %+v", d.Summary, d.Sinks[0])
	}
	d := diffOf([]*taint.Finding{of("one", "a.go")}, []*taint.Finding{of("one", "b.go")})
	if len(d.Sinks) != 1 || len(d.Sinks[0].Unlisted.Symbols) != 2 {
		t.Errorf("another file: %+v", d.Sinks)
	}
}

// A name that only one result has unnamed sources of is said with 0 on the other side.
func TestDiffNamesUnnamedSourcesOfOneResultOnly(t *testing.T) {
	unnamed := func(n int) *taint.Finding {
		f := diffFinding("sql", 1, 9)
		f.OtherSourcesCount = n
		return f
	}
	for _, c := range []struct{ old, cur int }{{0, 2}, {2, 0}} {
		d := diffOf([]*taint.Finding{unnamed(c.old)}, []*taint.Finding{unnamed(c.cur)})
		want := []DiffUnlistedSymbol{{Symbol: "src", Old: c.old, New: c.cur}}
		if len(d.Sinks) != 1 || !slices.Equal(d.Sinks[0].Unlisted.Symbols, want) {
			t.Errorf("%+v: %+v", c, d.Sinks)
		}
	}
}

// Each part of the evidence that differs is named, and no other; a result has no difference from itself.
func TestDiffNamesEveryPartThatDiffers(t *testing.T) {
	guarded := func(f *taint.Finding) { f.GuardedBy = []taint.SinkCheck{{Check: "c"}} }
	conditional := func(f *taint.Finding) { f.ConditionalNodes = []taint.ConditionalNode{{Function: "f"}} }
	shared := func(f *taint.Finding) { f.SharedState = []taint.SharedState{{Readers: 1}} }
	models := func(f *taint.Finding) { f.Models = []taint.ModelRef{{Symbol: "m"}} }
	for _, c := range []struct {
		change []func(*taint.Finding)
		want   []string
	}{
		{[]func(*taint.Finding){guarded, conditional}, []string{"conditional_nodes", "guarded_by"}},
		{[]func(*taint.Finding){conditional, shared}, []string{"conditional_nodes", "shared_state"}},
		{[]func(*taint.Finding){guarded, shared}, []string{"guarded_by", "shared_state"}},
		{[]func(*taint.Finding){models, guarded}, []string{"guarded_by", "models"}},
		{[]func(*taint.Finding){models, conditional, shared, guarded}, []string{"conditional_nodes", "guarded_by", "models", "shared_state"}},
	} {
		cur := diffFinding("sql", 1, 9)
		for _, change := range c.change {
			change(cur)
		}
		d := diffOf([]*taint.Finding{diffFinding("sql", 1, 9)}, []*taint.Finding{cur})
		if d.Summary != (DiffSummary{Changed: 1}) || !slices.Equal(d.Sinks[0].Changed[0].Differs, c.want) {
			t.Errorf("want %v: %+v %+v", c.want, d.Summary, d.Sinks)
		}
		cur.OtherSourcesCount = 3
		if d := diffOf([]*taint.Finding{cur}, []*taint.Finding{cur}); d.Summary != (DiffSummary{Unchanged: 1}) || len(d.Sinks) != 0 {
			t.Errorf("%v against itself: %+v %+v", c.want, d.Summary, d.Sinks)
		}
	}
}
