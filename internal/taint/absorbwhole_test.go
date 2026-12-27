package taint

import (
	"os"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A whole of a parameter without Elem.whole does not take a part that has it: a source found through the part forgets its
// type, and a read of a field with a rule of its own finds it (testdata/go/cases/absorbwhole).
func TestAbsorbKeepsTheCollectedPart(t *testing.T) {
	src, err := os.ReadFile(testutil.Testdata() + "/cases/absorbwhole/absorbwhole.go")
	if err != nil {
		t.Fatal(err)
	}
	const file = `model: a/b
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result0}]
- field: zz.Box.Host
  value_from: none
`
	got := wholeSourceRun(t, map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": string(src)}, file, ".")
	var want []string
	for _, whole := range []string{"Collected", "Callee"} {
		for _, part := range []string{"Collected", "Plain"} {
			for _, form := range []string{"WholeFirst", "PartFirst", "Inline"} {
				n := "whole" + whole + "Part" + part + form
				want = append(want, n+"Path") // a field with no rule of its own: found whatever the marks are
				if whole == "Collected" || part == "Collected" {
					want = append(want, n+"Host")
				}
			}
		}
	}
	// With the mark on neither, whether Host is found is not what this rule decides (the mark does not cross the call that
	// gave the whole back), so nothing is expected of it either way.
	got = slices.DeleteFunc(got, func(n string) bool {
		return n == "wholeCalleePartPlainWholeFirstHost" || n == "wholeCalleePartPlainPartFirstHost" || n == "wholeCalleePartPlainInlineHost"
	})
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}
