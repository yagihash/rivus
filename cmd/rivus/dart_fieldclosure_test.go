package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A closure kept in a field writes an object (testdata/dart/cases/fieldclosure). The lines marked `lost` do not follow
// the write, and say so in a note; no other line does. A function that ends in F follows the write and has a finding.
func TestDartFieldClosureNote(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "fieldclosure")
	src := fx.read(t, "fieldclosure.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+F)\(\)`).FindAllStringSubmatch(src, -1)
	var want []int
	for i, line := range strings.Split(src, "\n") {
		if strings.HasSuffix(line, "// lost") {
			want = append(want, i+1)
		}
	}
	if len(cases) != 3 || len(want) != 7 {
		t.Fatalf("%d F cases and %d lost lines read from the fixture", len(cases), len(want))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		var got []int
		res := fx.analyze(t, flags)
		found := sinkFuncs(res)
		for _, u := range res.Uncertainties {
			if u.Kind == taint.KindUnsupported && strings.Contains(u.Detail, "a closure kept in a value writes") {
				got = append(got, u.Position.Line)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%v: notes on lines %v, want %v", flags, got, want)
		}
		for _, m := range cases {
			if !found[m[1]] {
				t.Errorf("%v: %s: no finding", flags, m[1])
			}
		}
	}
}
