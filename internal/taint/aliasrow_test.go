package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A row of a user with alias whose argument is an interface reaches what the interface refers to
// (testdata/go/cases/aliasrow). Where that cannot be told, the write has a note.
func TestAliasRowOfAnInterfaceArgument(t *testing.T) {
	dir := filepath.Join(testutil.Testdata(), "cases", "aliasrow")
	rules := testutil.Layered(t, nil, filepath.Join(testutil.Testdata(), "rules.yaml"),
		filepath.Join(testutil.Testdata(), "rules.rules.yaml"), filepath.Join(dir, "rows.yaml"))
	checkCaseRules(t, "aliasrow", rules)

	src, err := os.ReadFile(filepath.Join(dir, "aliasrow.go"))
	if err != nil {
		t.Fatal(err)
	}
	// a write whose target cannot be told ends in "noted", a kept writer whose target is not made there in "kept"
	var noted, kept []int
	for i, l := range strings.Split(string(src), "\n") {
		switch {
		case strings.HasSuffix(l, " noted"):
			noted = append(noted, i+1)
		case strings.HasSuffix(l, " // kept"):
			kept = append(kept, i+1)
		}
	}
	res, _ := runCaseRules(t, "aliasrow", rules)
	var gotNoted, gotKept []int
	for _, u := range res.Uncertainties {
		switch {
		case u.Kind == KindUnsupported:
			gotNoted = append(gotNoted, u.Position.Line)
		case u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, keptRowDetail[:40]):
			gotKept = append(gotKept, u.Position.Line)
		}
	}
	for _, c := range []struct {
		what      string
		got, want []int
	}{{"a write", gotNoted, noted}, {"a kept writer", gotKept, kept}} {
		slices.Sort(c.got)
		if !slices.Equal(c.got, c.want) {
			t.Errorf("lines with a note of %s: %v, want %v", c.what, c.got, c.want)
		}
	}
}
