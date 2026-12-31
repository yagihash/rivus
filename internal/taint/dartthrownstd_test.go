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

// The built-in models put what a function of the Dart SDK that parses or decodes is given in the exception it throws: each
// function of testdata/dart/cases/thrownstd whose name ends in N has a finding, and no other, and none has a note on what
// an exception may carry.
func TestBuiltinModelsPutAValueInADartException(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_thrownstd.jsonl")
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
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/thrownstd/rules.yaml", "../../testdata/dart/cases/thrownstd/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	name := func(fn string) string { return fn[strings.LastIndex(fn, "#")+1:] }
	var found []string
	for _, f := range res.Findings {
		found = append(found, name(f.Sink.Func))
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && strings.HasPrefix(u.Detail, "an exception thrown by ") {
			t.Errorf("a note in %s: %s", name(u.Func), u.Detail)
		}
	}
	slices.Sort(found)
	found = slices.Compact(found)
	want := []string{
		"base64CodecSourceN", "base64DecodeSourceN", "base64ResultN", "bigIntResultN", "bigIntSourceN", "dateTimeSourceN",
		"doubleSourceN", "intSourceN", "jsonCodecSourceN", "jsonDecodeSourceN", "numMessageN", "uriSourceN", "utf8SourceN",
		"wholeN",
	}
	if !slices.Equal(found, want) {
		t.Errorf("findings in %v, want %v", found, want)
	}
}
