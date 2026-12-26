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
