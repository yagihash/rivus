package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// A closure kept in a field writes an object (testdata/dart/cases/fieldclosure). A function that ends in N does not
// follow the write, and says so in a note. One that ends in F follows it: a finding and no note. One that ends in C has
// neither a write that carries data nor a note.
func TestDartFieldClosureNote(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "fieldclosure")
	src := fx.read(t, "fieldclosure.dart")
	cases := regexp.MustCompile(`(?m)^void (\w+[NFC])\(\)`).FindAllStringSubmatch(src, -1)
	if len(cases) != 8 {
		t.Fatalf("%d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		noted := map[string]bool{}
		res := fx.analyze(t, flags)
		found := sinkFuncs(res)
		for _, u := range res.Uncertainties {
			if u.Kind == taint.KindUnsupported && strings.Contains(u.Detail, "a closure kept in a value writes") {
				noted[u.Func[strings.LastIndex(u.Func, "#")+1:]] = true
			}
		}
		for _, m := range cases {
			if strings.HasSuffix(m[1], "F") && !found[m[1]] {
				t.Errorf("%v: %s: no finding", flags, m[1])
			}
			if want := strings.HasSuffix(m[1], "N"); noted[m[1]] != want {
				t.Errorf("%v: %s: note = %v, want %v (noted: %v)", flags, m[1], noted[m[1]], want, noted)
			}
		}
	}
}
