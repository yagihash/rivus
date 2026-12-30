package taint

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

func TestUnknownDestinationNotes(t *testing.T) {
	t.Parallel()
	res, _ := runCase(t, "lostdest")
	checkDestMarks(t, res, "lostdest", 19)
}

// A branch that joins what a row with alias returns has a note (testdata/go/cases/joinedrow).
func TestJoinedRowNotes(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "cases", "joinedrow")
	rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(dir, "rows.yaml"))
	res, _ := runCaseRules(t, "joinedrow", rules)
	checkDestMarks(t, res, "joinedrow", 2)
}

// checkDestMarks checks the marks of a case: the lines marked @note are those of the notes (notes of them at least), no
// other line has one, and each line marked @found is the source of a finding.
func checkDestMarks(t *testing.T, res *Result, name string, notes int) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(testutil.Testdata(), "cases", name, name+".go"))
	if err != nil {
		t.Fatal(err)
	}
	marks := map[string][]int{}
	for i, l := range strings.Split(string(src), "\n") {
		if _, mark, ok := strings.Cut(l, "// @"); ok && !strings.HasPrefix(l, "//") {
			marks[mark] = append(marks[mark], i+1)
		}
	}
	noted, unmodeled, found := map[int]bool{}, map[int]bool{}, map[int]bool{}
	for _, u := range res.Uncertainties {
		switch {
		case u.Kind == KindUnsupported && strings.Contains(u.Detail, "through a reference taken from"):
			noted[u.Position.Line] = true
		case u.Kind == KindUnmodeledLibraryCall:
			unmodeled[u.Position.Line] = true
		}
	}
	for _, f := range res.Findings {
		found[f.Source.Position.Line] = true
	}
	if got := slices.Sorted(maps.Keys(noted)); len(marks["note"]) < notes || !slices.Equal(got, marks["note"]) {
		t.Errorf("notes on lines %v, want %v", got, marks["note"])
	}
	for _, l := range marks["unmodeled"] {
		if !unmodeled[l] {
			t.Errorf("line %d: no note of a call with no model", l)
		}
	}
	for _, l := range marks["found"] {
		if !found[l] {
			t.Errorf("line %d: no finding", l)
		}
	}
}
