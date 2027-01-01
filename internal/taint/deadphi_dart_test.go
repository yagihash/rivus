package taint

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// The Dart counterpart of deadphi_test.go (testdata/dart/cases/deadphi; the IR is the extractor's output for it): a case is a
// function with a source, F must be found and C must not.
func TestADartJoinDoesNotReadTheArmThatAConstantRulesOut(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_deadphi.jsonl")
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
	src, err := os.ReadFile("../../testdata/dart/cases/deadphi/lib/join.dart")
	if err != nil {
		t.Fatal(err)
	}
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/deadphi/rules.yaml", "../../testdata/dart/cases/deadphi/rules.rules.yaml")
	texts := ir.NewStreamTexts(prog)
	seen := map[string]bool{}
	for _, f := range New(g, texts, sites.Enumerate(ir.MemSource(prog), texts, rules), rules, DefaultOptions()).Run().Findings {
		seen[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
	}
	cases := regexp.MustCompile(`(?m)^void (\w+[FC])\(`).FindAllStringSubmatch(string(src), -1)
	if len(cases) < 13 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, m := range cases {
		if want := strings.HasSuffix(m[1], "F"); seen[m[1]] != want {
			t.Errorf("%s: finding = %v, want %v", m[1], seen[m[1]], want)
		}
	}
}
