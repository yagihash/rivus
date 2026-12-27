package report

import (
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// In one directory, NEW can have no finding left that tells where the project is (bin/ here), while a note still names a
// function there by its URI: what both results write the same way is the same.
func TestDiffInOneDirectoryDoesNotDependOnTheRootFoundInEach(t *testing.T) {
	const run = "file:///p/bin/main.dart#A.run"
	// kept is in lib/; inBin is in bin/, and is what gives the root
	kept := func() *taint.Finding {
		f := diffFinding("sql", 1, 9)
		f.Source.Func, f.Sink.Func = "package:p/lib.dart#viaLib", "package:p/lib.dart#viaLib"
		f.Uncertainties = []*taint.Uncertainty{{Kind: "dynamic_dispatch", Candidates: []string{run}}}
		f.OtherSources = []taint.OtherSource{{SiteRef: diffSite("other", 2)}}
		f.Source.Symbol, f.OtherSourcesCount = run, 3
		return f
	}
	inBin := diffFinding("sql", 3, 4)
	inBin.Source.Func, inBin.Source.Position.File = "file:///p/bin/main.dart#f", "bin/main.dart"
	inBin.Sink.Func, inBin.Sink.Position.File = inBin.Source.Func, "bin/main.dart"

	d := diffOf([]*taint.Finding{kept(), inBin}, []*taint.Finding{kept()})
	if d.Summary != (DiffSummary{Removed: 1, Unchanged: 2}) || len(d.Sinks) != 1 || d.Sinks[0].Unlisted != nil {
		t.Errorf("%+v %+v", d.Summary, d.Sinks)
		for _, s := range d.Sinks {
			t.Log(s.Unlisted, s.Changed)
		}
	}
	// a source that NEW may only not name is marked, though only one side knows the root
	gone := kept()
	gone.OtherSources = []taint.OtherSource{{SiteRef: diffSite(run, 5)}}
	d = diffOf([]*taint.Finding{gone, inBin}, []*taint.Finding{kept()})
	marked := false
	for _, s := range d.Sinks {
		for _, r := range s.Removed {
			marked = marked || r.Position.Line == 5 && r.MayBeUnlisted
		}
	}
	if !marked {
		t.Errorf("may_be_unlisted: %+v", d.Sinks)
	}
}
