package taint

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// Each shape of testdata/dart/cases/missnotes whose flow is not followed has its note, in the function where the bench and a
// reader look for it, and its controls have none.
func TestDartShapesThatAreNotFollowedAreNoted(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_missnotes.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prog, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/missnotes/rules.yaml", "../../testdata/dart/cases/missnotes/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	noted := map[string][]string{}
	for _, u := range res.Uncertainties {
		name := u.Func[strings.LastIndex(u.Func, "#")+1:]
		for _, d := range []string{dynamicElemDetail, lateCaptureDetail, capturedPutDetail} {
			if u.Detail == d && !slices.Contains(noted[d], name) {
				noted[d] = append(noted[d], name)
			}
		}
	}
	for detail, want := range map[string][]string{
		dynamicElemDetail: {"firstN", "handsListN", "lastN", "singleN"},
		lateCaptureDetail: {"assignedInLoopN", "lateN", "readInLoopN"},
		capturedPutDetail: {"withObjectN$1"},
	} {
		got := noted[detail]
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("notes in %v, want %v: %s", got, want, detail)
		}
	}
}
