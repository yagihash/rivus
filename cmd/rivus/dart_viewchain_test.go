package main

import (
	"regexp"
	"strings"
	"testing"
)

// A write through a view of a list or of a map reaches it however long the chain of copies and `toList()` between them is
// (internal/taint/chainwalk.go): testdata/dart/cases/viewchain. A function that ends in N has a finding, one that ends in C none.
func TestDartViewChains(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "viewchain")
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(fx.read(t, "viewchain.dart"), -1)
	if len(cases) < 14 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	seen := map[string]bool{}
	for _, f := range fx.analyze(t, nil).Findings {
		seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
	}
	for _, m := range cases {
		if want := strings.HasSuffix(m[1], "N"); seen[m[1]] != want {
			t.Errorf("%s: finding %v, want %v", m[1], seen[m[1]], want)
		}
	}
}
