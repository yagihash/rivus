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

// The built-in rows of jsonDecode and JsonCodec.decode call the reviver with the text and put what it returns in the
// result: each function of testdata/dart/cases/reviver whose name ends in N has a finding from its source, and no other.
func TestDartDecodersCallTheReviver(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_reviver.jsonl")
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
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/reviver/rules.yaml", "../../testdata/dart/cases/reviver/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	var found []string
	for _, f := range res.Findings {
		// a source in a function literal is that of the function around it
		name, _, _ := strings.Cut(f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:], "$")
		found = append(found, name)
	}
	slices.Sort(found)
	found = slices.Compact(found)
	// `read` is the reviver that decodeRead gives, where the source of acrossReturnedN is
	want := []string{"acrossN", "codecN", "codecReturnedN", "keyN", "read", "returnedN", "valueN"}
	if !slices.Equal(found, want) {
		t.Errorf("findings from %v, want %v", found, want)
	}
	noted := slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool {
		return u.Kind == KindAssumedCall && strings.HasSuffix(u.Func, "#given")
	})
	if !noted {
		t.Error("no assumed_call on the call that is given a reviver that is not known there")
	}
}
