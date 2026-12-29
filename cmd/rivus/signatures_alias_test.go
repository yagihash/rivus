package main

import (
	"fmt"
	"slices"
	"testing"
)

// The type arguments written on a generic alias are put in the declaration before the signature is held against it, so an
// entry that fits is not left out as another type. A call does not meet an entry by the name of an alias, and the entry
// is listed in unmatched_rules.
func TestSignatureOfGenericAlias(t *testing.T) {
	const main = "package main\n\nimport \"example.com/sig/lib\"\n\nfunc main() {\n\tvar a lib.Alias[string]\n\ta.Load(\"q\", \"x\")\n}\n"
	const lib = "package lib\n\ntype Box[T any] struct{}\n\nfunc (*Box[T]) Load(s string, t T) {}\n\ntype Alias[T any] = Box[T]\n"
	const symbol = "(*example.com/sig/lib.Alias[string]).Load"
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/sig\n\ngo 1.26\n", "main.go": main, "lib/lib.go": lib})
	for _, c := range []struct {
		signature         string
		checks, unmatched []string
	}{
		{"func(string, string)", nil, []string{symbol}},
		{"func(string, int)", []string{"mismatch [func(s string, t string)]"}, nil},
	} {
		t.Run(c.signature, func(t *testing.T) {
			rule := writeFiles(t, map[string]string{"m.yaml": "model: example/sig\nlanguage: go\nentries:\n- function: \"" + symbol +
				"\"\n  signature: " + c.signature + "\n  used_as: [{label: sql.statement, at: arg0}]\n"}) + "/m.yaml"
			rep, _, err := analyzeReport(t, "-C", dir, "-rules", rule, "./...")
			if err != nil {
				t.Fatal(err)
			}
			var checks, unmatched []string
			for _, s := range rep.Summary.SignatureChecks {
				checks = append(checks, fmt.Sprintf("%s %v", s.Result, s.Actual))
			}
			for _, u := range rep.Summary.UnmatchedRules {
				unmatched = append(unmatched, u.Symbol)
			}
			if !slices.Equal(checks, c.checks) || !slices.Equal(unmatched, c.unmatched) {
				t.Errorf("signature checks %q, unmatched %q, want %q and %q", checks, unmatched, c.checks, c.unmatched)
			}
		})
	}
}
