package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// What goes through a channel is still the same object (testdata/go/cases/chanptr): a function whose name ends in F has a
// flow that is found, and one that ends in C has none. A write through a received pointer says that it goes by an alias, as one
// through a pointer read from a list does.
func TestCaseChanPointer(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/chanptr/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	found, aliased := map[string]bool{}, map[string]bool{}
	for _, f := range prog.engine(prog.sites(rules), rules, DefaultOptions()).Run().Findings {
		// the source of a flow of a function or of one of its closures; fill is what fillF calls
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		name, _, _ = strings.Cut(name, "$")
		if name == "fill" {
			name = "fillF"
		}
		found[name] = true
		for _, u := range f.Uncertainties {
			if u.Kind == KindPointerAlias {
				aliased[name] = true
			}
		}
	}
	for _, n := range []string{"PointerF", "SelectF"} {
		if !aliased[n] {
			t.Errorf("%s: want the note pointer_alias", n)
		}
	}
	for _, n := range []string{"OfChanF", "ReplyF", "PointerF", "fillF", "SelectF", "RangeF", "CapturedCopyF"} {
		if !found[n] {
			t.Errorf("%s: the flow is not found", n)
		}
	}
	for _, n := range []string{"OfChanC", "ReplyC", "PointerC", "CapturedCopyC"} {
		if found[n] {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
}
