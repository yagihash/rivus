package main

import (
	"regexp"
	"strings"
	"testing"
)

// A list of objects given to a constructor and kept in a field: a field of an element reaches the same field of the element read back
// through the holder and no other field of it (testdata/dart/cases/ctorlist; internal/taint's fieldPrefix goes on through `[0]`). A
// function whose name ends in F has a finding, one that ends in C has none. Both without and with -numeric-taint.
func TestDartCtorListElementFields(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "ctorlist")
	src := fx.read(t, "ctorlist.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(src, -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		rep := fx.analyze(t, flags)
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
		}
		for _, m := range cases {
			name := m[1]
			switch {
			case strings.HasSuffix(name, "F") && !seen[name]:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case strings.HasSuffix(name, "C") && seen[name]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
