package taint

import (
	"fmt"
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

	// a write whose target cannot be told ends in "noted", a kept writer that a write is not followed through in "kept"
	var noted, kept []string
	for _, file := range []string{"aliasrow.go", "kept.go"} {
		src, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(src), "\n") {
			at := fmt.Sprintf("%s:%d", file, i+1)
			switch {
			case strings.HasSuffix(l, " noted"):
				noted = append(noted, at)
			case strings.HasSuffix(l, " // kept"):
				kept = append(kept, at)
			}
		}
	}
	res, _ := runCaseRules(t, "aliasrow", rules)
	var gotNoted, gotKept []string
	for _, u := range res.Uncertainties {
		at := fmt.Sprintf("%s:%d", filepath.Base(u.Position.File), u.Position.Line)
		switch {
		case u.Kind == KindUnsupported:
			gotNoted = append(gotNoted, at)
		case u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, keptRowDetail[:40]):
			gotKept = append(gotKept, at)
		}
	}
	for _, c := range []struct {
		what      string
		got, want []string
	}{{"a write", gotNoted, noted}, {"a kept writer", gotKept, kept}} {
		slices.Sort(c.got)
		slices.Sort(c.want)
		if !slices.Equal(c.got, c.want) {
			t.Errorf("lines with a note of %s: %v, want %v", c.what, c.got, c.want)
		}
	}
}
