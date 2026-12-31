package taint

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// An object that a member hands out of the values or the entries of a map is the object that the map holds: each function of
// testdata/dart/cases/mapelemout whose name ends in F has a finding, and no other.
func TestDartElementHandedOutOfAMapView(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_mapelemout.jsonl")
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
	src, err := os.ReadFile("../../testdata/dart/cases/mapelemout/lib/mapelemout.dart")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*F)\(\)`).FindAllStringSubmatch(string(src), -1) {
		want = append(want, m[1])
	}
	slices.Sort(want)
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/mapelemout/rules.yaml", "../../testdata/dart/cases/mapelemout/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	var found []string
	for _, f := range res.Findings {
		found = append(found, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:])
	}
	slices.Sort(found)
	found = slices.Compact(found)
	if len(want) != 19 || !slices.Equal(found, want) {
		t.Errorf("findings in %v, want %v", found, want)
	}
}
