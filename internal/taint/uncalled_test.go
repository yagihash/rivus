package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A read (a write) of a member whose getters (setters) are too many to call says so where it is; one that says nothing of
// them has no note.
func TestUncalledAccessorsAreRecorded(t *testing.T) {
	notes := func(uncalled int) []string {
		f := &ir.Func{
			ID:     "m#f",
			Symbol: "m#f",
			Params: []ir.Param{{Name: "d"}},
			Locals: []ir.Local{{Name: "d"}, {}},
			Blocks: []ir.Block{{
				ID: 0,
				Instrs: []ir.Instr{
					{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
					{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Field: "a", Uncalled: uncalled, Pos: ir.Pos{File: "a.dart", Line: 2, Offset: 20}},
					{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 1}, Field: "b", Uncalled: uncalled, Pos: ir.Pos{File: "a.dart", Line: 3, Offset: 30}},
				},
				Term: ir.Term{Kind: ir.TermReturn},
			}},
			Roots: []ir.BlockID{0},
			Entry: true,
		}
		prog := &ir.Program{Funcs: []*ir.Func{f}}
		if err := prog.Validate(); err != nil {
			t.Fatal(err)
		}
		g, err := sg.Build(ir.MemSource(prog))
		if err != nil {
			t.Fatal(err)
		}
		rules := &model.Rules{}
		rules.Sinks = map[string][]model.Sink{}
		st := sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules)
		var out []string
		for _, u := range New(g, ir.NewStreamTexts(prog), st, rules, DefaultOptions()).Run().Uncertainties {
			if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "candidate_limit: ") {
				out = append(out, u.Detail)
			}
		}
		return out
	}
	got := strings.Join(notes(40), "\n")
	for _, want := range []string{"the member a of this dynamic value may be any of 40 getters", "the member b of this dynamic value may be any of 40 setters"} {
		if !strings.Contains(got, want) {
			t.Errorf("no note %q in %q", want, got)
		}
	}
	if got := notes(0); len(got) != 0 {
		t.Errorf("notes where every accessor is called: %q", got)
	}
}
