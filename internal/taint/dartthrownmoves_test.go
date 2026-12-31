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

// A move to `throw` or `throw.name` puts the value in the exception a function of the Dart SDK throws: each function of
// testdata/dart/cases/thrownmoves whose name ends in N has a finding, and no other. A call of a function that says so has
// no note on what its exception may carry; the others keep it. A future's catchError gets neither what a model puts in the
// exception nor what a body that is read throws (bodyCatchError, modelCatchError).
func TestModelPutsAValueInADartException(t *testing.T) {
	f, err := os.Open("../../testdata/ir/dart_thrownmoves.jsonl")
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
	rules := testutil.Layered(t, nil, "../../testdata/dart/cases/thrownmoves/rules.yaml", "../../testdata/dart/cases/thrownmoves/rules.rules.yaml")
	res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
	name := func(fn string) string { return fn[strings.LastIndex(fn, "#")+1:] }
	var found, noted []string
	for _, f := range res.Findings {
		found = append(found, name(f.Sink.Func))
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && strings.HasPrefix(u.Detail, "an exception thrown by ") {
			noted = append(noted, name(u.Func))
		}
	}
	slices.Sort(found)
	found = slices.Compact(found)
	want := []string{"awaitedN", "callerN", "castN", "fieldN", "interpolatedN", "otherTypeN", "toStringN", "wholeN"}
	if !slices.Equal(found, want) {
		t.Errorf("findings in %v, want %v", found, want)
	}
	if want := []string{"unmodelledC"}; !slices.Equal(noted, want) {
		t.Errorf("notes in %v, want %v", noted, want)
	}
}
