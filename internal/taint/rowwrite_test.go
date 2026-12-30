package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A write that a row of a user makes to the content of a writer that is, or may be, a response has a note and no finding
// (testdata/go/cases/rowresponse).
func TestRowWriteToAResponse(t *testing.T) {
	dir := filepath.Join(testutil.Testdata(), "cases", "rowresponse")
	rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(dir, "rows.yaml"), filepath.Join(dir, "rows.rules.yaml"))

	src, err := os.ReadFile(filepath.Join(dir, "rowresponse.go"))
	if err != nil {
		t.Fatal(err)
	}
	var want []int
	for i, l := range strings.Split(string(src), "\n") {
		if strings.HasSuffix(l, " // noted") {
			want = append(want, i+1)
		}
	}
	res, _ := runCaseRules(t, "rowresponse", rules)
	var got []int
	for _, u := range res.Uncertainties {
		if u.Kind == KindDynamicDispatch && strings.HasSuffix(u.Detail, "was not taken as a sink") {
			got = append(got, u.Position.Line)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("lines with the note: %v, want %v", got, want)
	}
	for _, f := range res.Findings {
		if f.Category == "xss" {
			t.Errorf("a finding at line %d, want only a note", f.Sink.Position.Line)
		}
	}
}
