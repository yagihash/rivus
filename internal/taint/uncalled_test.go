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
	more := func(uncalled int) int {
		if uncalled == 0 {
			return 0
		}
		return uncalled + 1
	}
	notes := func(uncalled int, dep bool) []string {
		f := &ir.Func{
			ID:     "m#f",
			Symbol: "m#f",
			Params: []ir.Param{{Name: "d"}},
			Locals: []ir.Local{{Name: "d"}, {}, {}},
			Blocks: []ir.Block{{
				ID: 0,
				Instrs: []ir.Instr{
					{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
					{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Field: "a", Uncalled: uncalled, Pos: ir.Pos{File: "a.dart", Line: 2, Offset: 20}},
					{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 1}, Field: "b", Uncalled: uncalled, Pos: ir.Pos{File: "a.dart", Line: 3, Offset: 30}},
					// a second read, with more getters
					{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{2}, Args: []ir.LocalID{0}, Field: "c", Uncalled: more(uncalled), Pos: ir.Pos{File: "a.dart", Line: 4, Offset: 40}},
				},
				Term: ir.Term{Kind: ir.TermReturn},
			}},
			Roots: []ir.BlockID{0},
			Entry: !dep,
			Dep:   dep,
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
				if u.Dependency != dep {
					t.Errorf("Dependency = %v: %q", u.Dependency, u.Detail)
				}
				out = append(out, u.Detail)
			}
		}
		return out
	}
	for dep, wants := range map[bool][]string{
		false: {"the member a of this dynamic value may be any of 40 getters", "the member b of this dynamic value may be any of 40 setters", "the member c of this dynamic value may be any of 41 getters"},
		// a dependency's function is told once for its reads and once for its writes
		true: {"reads a member of a dynamic value that may be any of 41 getters", "[2 such reads in the function; the number is the largest", "writes a member of a dynamic value that may be any of 40 setters"},
	} {
		got := notes(40, dep)
		count := 3
		if dep {
			count = 2
		}
		if len(got) != count {
			t.Errorf("dep=%v: %d notes, want %d: %q", dep, len(got), count, got)
		}
		for _, want := range wants {
			if !strings.Contains(strings.Join(got, "\n"), want) {
				t.Errorf("dep=%v: no note %q in %q", dep, want, got)
			}
		}
		if got := notes(0, dep); len(got) != 0 {
			t.Errorf("dep=%v: notes where every accessor is called: %q", dep, got)
		}
	}
}
