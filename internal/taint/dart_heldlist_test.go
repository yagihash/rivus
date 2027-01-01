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

// An object that holds a list keeps the fields of the list's elements apart when another object keeps it in a field:
// the constructor only keeps the object, so no element moves. Each function of testdata/dart/cases/heldlist whose
// name ends in F has a finding (the field that was written is read), and those that end in C have none. The IR is that
// of the sources (testdata/ir/dart_heldlist.jsonl), so that this runs without the Dart SDK.
func TestDartCaseHeldList(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_heldlist.jsonl")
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
	src, err := os.ReadFile("../../testdata/dart/cases/heldlist/lib/heldlist.dart")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	cases := regexp.MustCompile(`(?m)^ *void (\w+[FC])\(`).FindAllStringSubmatch(string(src), -1)
	for _, m := range cases {
		if strings.HasSuffix(m[1], "F") {
			want = append(want, m[1])
		}
	}
	slices.Sort(want)
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/heldlist/rules.yaml", "../../testdata/dart/cases/heldlist/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, DefaultOptions()).Run()
	var found []string
	for _, f := range res.Findings {
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
		found = append(found, name[strings.LastIndex(name, ".")+1:])
	}
	slices.Sort(found)
	found = slices.Compact(found)
	// run* only calls the method of the same name without "run": the sink is in the method
	want = slices.DeleteFunc(want, func(n string) bool { return strings.HasPrefix(n, "run") })
	if len(cases) != 19 || !slices.Equal(found, want) {
		t.Errorf("%d cases; findings in %v, want %v", len(cases), found, want)
	}
}
