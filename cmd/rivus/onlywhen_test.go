package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// A condition that is in not_when of the rule "plain" and in only_when of the rule "css" leaves each call to exactly
// one of them, and to "plain" where it cannot be decided (testdata/go-only-when).
func TestGoOnlyWhenIsTheComplementOfNotWhen(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-only-when")
	var rep report.Report
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// by the function that holds the source: the sink of the helpers is in the helper
	want := []string{
		"callerBranch plain", "callerMatch css", "callerOther plain", "callerRaw css", "callerRaw plain", "callerUndecided plain",
		"constantBranch plain", "constantMatch css", "constantOther plain", "constantUndecided plain",
		"deepMatch css",
		"headerBranch plain", "headerMatch css", "headerOther plain", "headerUndecided plain",
		"mapBranch plain", "mapMatch plain", "mapOther plain", "mapUndecided plain",
		"pickCSS css", "rawOther plain",
		"writerMatch css", "writerOther plain",
	}
	found, noted := onlyWhenOutcome(rep, ".")
	if !slices.Equal(found, want) {
		t.Errorf("findings %v, want %v", found, want)
	}
	// the writer of a field: "plain" says that it was not taken as a sink, "css" says nothing
	if wantNoted := []string{"elsewhere (example.com/onlywhen/lib.Out)"}; !slices.Equal(noted, wantNoted) {
		t.Errorf("notes %v, want %v", noted, wantNoted)
	}
}

// The same of a map of Dart (testdata/dart/cases/onlywhen).
func TestDartOnlyWhenIsTheComplementOfNotWhen(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "onlywhen")
	found, _ := onlyWhenOutcome(fx.analyze(t, nil, "-no-project-rules"), "#")
	want := []string{"constMatch css", "literalMatch css", "mapBranch plain", "mapOther plain", "mapUndecided plain"}
	if !slices.Equal(found, want) {
		t.Errorf("findings %v, want %v", found, want)
	}
}

// onlyWhenOutcome is what a run says: each finding by the function of its source and its category, and each sink that
// was not taken, by the function and the symbol of the note.
func onlyWhenOutcome(rep report.Report, sep string) (found, noted []string) {
	for _, f := range rep.Findings {
		found = append(found, f.Source.Func[strings.LastIndex(f.Source.Func, sep)+1:]+" "+f.Category)
	}
	for _, u := range rep.Uncertainties {
		if strings.Contains(u.Detail, "was not taken as a sink") {
			noted = append(noted, u.Func[strings.LastIndex(u.Func, sep)+1:]+" ("+u.Symbol+")")
		}
	}
	slices.Sort(found)
	slices.Sort(noted)
	return found, noted
}
