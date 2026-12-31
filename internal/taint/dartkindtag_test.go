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

// The values of different kinds in one container are told apart by their constant kind field in Dart too: each function of
// testdata/dart/cases/kindtag whose name ends in F has a finding, and those that end in C have none. The IR is that of the
// sources (testdata/ir/dart_kindtag.jsonl), so that this runs without the Dart SDK.
func TestDartCaseKindTag(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_kindtag.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prog, err := ir.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	// A `late final` field can be written after the constructor, so it is not one the IR calls final.
	final := map[string]bool{}
	for _, ty := range prog.Types {
		for _, fd := range ty.Fields {
			if fd.Name == "kind" {
				final[string(ty.ID)[strings.LastIndex(string(ty.ID), "#")+1:]] = fd.Final
			}
		}
	}
	if !final["Frame"] || final["LateFinal"] || final["Changed"] {
		t.Errorf("kind fields that are final: Frame %v, LateFinal %v, Changed %v, want true, false, false",
			final["Frame"], final["LateFinal"], final["Changed"])
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("../../testdata/dart/cases/kindtag/lib/kindtag.dart")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*F)\(`).FindAllStringSubmatch(string(src), -1) {
		want = append(want, m[1])
	}
	slices.Sort(want)
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/kindtag/rules.yaml", "../../testdata/dart/cases/kindtag/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, DefaultOptions()).Run()
	var found []string
	for _, f := range res.Findings {
		found = append(found, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:])
	}
	slices.Sort(found)
	found = slices.Compact(found)
	if len(want) != 24 || !slices.Equal(found, want) {
		t.Errorf("findings in %v, want %v", found, want)
	}
}
