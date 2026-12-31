package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A key of a Dart map that is read through `entries` is not lost across a call: testdata/dart/cases/mapentry, and mapentrykept
// for the entries that are read by no field name. The cases are told by the end of their names: F has a finding; N reads the
// constant side of a map and has one that says that the elements are not told apart; C has none. A helper's name starts with `_`.
func TestDartMapEntryKeysCrossCalls(t *testing.T) {
	t.Parallel()
	for dir, least := range map[string]int{"mapentry": 35, "mapentrykept": 4} {
		fx := dartFixture(t, dir)
		src := fx.read(t, "entries.dart")
		for _, flags := range [][]string{nil, {"-numeric-taint"}} {
			rep := fx.analyze(t, flags)
			seen := sourceFuncs(rep)
			cases := 0
			for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*[FNC])\(`).FindAllStringSubmatch(src, -1) {
				cases++
				if want := !strings.HasSuffix(m[1], "C"); seen[m[1]] != want {
					t.Errorf("%s %v: %s: finding = %v, want %v", dir, flags, m[1], seen[m[1]], want)
				}
			}
			if cases < least {
				t.Errorf("%s %v: only %d cases read from the fixture", dir, flags, cases)
			}
			for _, f := range rep.Findings {
				name := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
				if strings.HasSuffix(name, "N") && !slices.ContainsFunc(f.Uncertainties, func(u *taint.Uncertainty) bool {
					return u.Kind == taint.KindContainerImprecision
				}) {
					t.Errorf("%s %v: %s: a finding of the constant side with no note", dir, flags, name)
				}
			}
		}
	}
}
