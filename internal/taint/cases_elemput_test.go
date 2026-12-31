package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// What a callee puts into a slice or on a channel that it was given is still the same object (testdata/go/cases/elemput): a
// function whose name ends in F has a flow that is found, with the note pointer_alias where it goes through a callee, and one
// that ends in C has none.
func TestCaseElemPut(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/elemput/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	found, aliased := map[string]bool{}, map[string]bool{}
	for _, f := range prog.engine(prog.sites(rules), rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		found[name] = true
		for _, u := range f.Uncertainties {
			if u.Kind == KindPointerAlias {
				aliased[name] = true
			}
		}
	}
	for _, n := range []string{"SliceF", "NamedF", "PointerF", "ChanF", "BoxChanF", "SelectF"} {
		if !found[n] || !aliased[n] {
			t.Errorf("%s: found %v, noted pointer_alias %v; want both", n, found[n], aliased[n])
		}
	}
	for _, n := range []string{"LocalSliceF", "LocalChanF"} {
		if !found[n] {
			t.Errorf("%s: the flow is not found", n)
		}
	}
	for _, n := range []string{"SliceC", "ChanC", "OtherChanC", "DeepC", "LocalSliceC", "LocalChanC"} {
		if found[n] {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
}
