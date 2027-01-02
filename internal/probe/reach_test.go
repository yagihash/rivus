package probe

import (
	"context"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// A function that reaches one that a run did not finish is cut, by whatever way it reaches it.
func TestWhatReachesAnUnfinishedFunctionIsCut(t *testing.T) {
	const pkg = "example.com/reach"
	prog, err := goir.Load("testdata/reach", []string{"./..."}, gossa.Options{Deps: true, Context: context.Background()})
	if err != nil {
		t.Fatal(err)
	}
	converted, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	graph, err := sg.BuildConsumingContext(context.Background(), ir.MemSource(converted))
	if err != nil {
		t.Fatal(err)
	}
	r, err := rules(nil)
	if err != nil {
		t.Fatal(err)
	}
	b := &bodies{eng: taint.New(graph, goir.NewTexts(prog), &sites.Result{}, r, taint.DefaultOptions()), graph: graph,
		unfinished: map[string]bool{pkg + ".leaf": true}}
	for name, want := range map[string]string{"Value": pkg + ".leaf", "Closure": pkg + ".leaf", "Printed": pkg + ".leaf", "Other": ""} {
		fn := graph.ByID[pkg+"."+name]
		if fn == nil {
			t.Fatalf("no %s", name)
		}
		if got := b.incomplete(fn); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
