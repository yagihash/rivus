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

// An element that a getter or a member hands out of a value that names no class is the element: it is read, and a write through
// it is read by the index. Each function of testdata/dart/cases/dynelem whose name ends in F has a finding (in it or in the
// function that it hands the list to), and no function whose name ends in C.
func TestDartElementOfAValueOfNoClassByAGetter(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_dynelem.jsonl")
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
	src, err := os.ReadFile("../../testdata/dart/cases/dynelem/lib/dynelem.dart")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^void ([a-z]\w*F)\(`).FindAllStringSubmatch(string(src), -1) {
		want = append(want, m[1])
	}
	// a case that hands its list to a function has its sink there, or in itself
	callee := map[string]string{"_readLast": "readParamF"}
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/dynelem/rules.yaml", "../../testdata/dart/cases/dynelem/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	var found []string
	for _, f := range res.Findings {
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
		switch {
		case callee[name] != "":
			name = callee[name]
		case strings.HasPrefix(name, "_write"): // _writeFirstF is what writeTypeVarFirstF calls
			name = "writeTypeVar" + strings.TrimPrefix(name, "_write")
		}
		found = append(found, name)
	}
	// the type variable cases have their sinks in the generic function
	for i, w := range want {
		want[i] = strings.Replace(w, "_write", "writeTypeVar", 1)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	slices.Sort(found)
	found = slices.Compact(found)
	if len(want) != 32 || !slices.Equal(found, want) {
		t.Errorf("findings in %v,\nwant %v (%d)", found, want, len(want))
	}
}
