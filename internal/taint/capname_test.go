package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// closureSummaries analyses a Dart program made by hand, with the project in the directory root: main makes a closure that
// captures its parameter and returns it. It gives the summaries as text, with root taken out of them.
func closureSummaries(t *testing.T, root string) string {
	t.Helper()
	uri := "file://" + root + "/main.dart"
	pos := ir.Pos{File: "main.dart", Line: 1}
	closure := ir.FuncID(uri + "#main$1")
	prog := &ir.Program{Funcs: []*ir.Func{
		{ID: ir.FuncID(uri + "#main"), Symbol: "main", Pos: pos, Entry: true, Roots: []ir.BlockID{0},
			Params: []ir.Param{{Name: "v", Class: ir.ClassString}},
			Locals: []ir.Local{{Class: ir.ClassString}, {Class: ir.ClassFunc}},
			Blocks: []ir.Block{{Instrs: []ir.Instr{
				{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: closure, Args: []ir.LocalID{0}},
			}, Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{1}}}}},
		{ID: closure, Pos: pos, Roots: []ir.BlockID{0},
			Params: []ir.Param{{Class: ir.ClassString, Captured: true}},
			Locals: []ir.Local{{Class: ir.ClassString}},
			Blocks: []ir.Block{{Instrs: []ir.Instr{{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0}},
				Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{0}}}}},
	}}
	if err := prog.Validate(); err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	rules := testutil.Rules(t)
	texts := ir.NewStreamTexts(prog)
	e := New(g, texts, sites.Enumerate(ir.MemSource(prog), texts, rules), rules, DefaultOptions())
	e.Run()
	var lines []string
	for fn, sum := range e.summaries {
		if sum == nil {
			continue
		}
		text, _, _ := summaryText(sum)
		lines = append(lines, strings.ReplaceAll(e.funcID(fn)+" "+text, root, "ROOT"))
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// The summaries do not depend on the directory the project is in: the steps of a closure's cells, whose order decides what
// the capped expansions reach, are named without it.
func TestTheDirectoryOfADartProjectDoesNotReachTheSummaries(t *testing.T) {
	a, b := closureSummaries(t, "/one/app"), closureSummaries(t, "/another/place/app")
	if !strings.Contains(a, "/cap:") {
		t.Fatalf("no step of a closure's cell in the summaries: the case does not check anything\n%s", a)
	}
	if a != b {
		t.Errorf("the summaries differ with the directory\n%s\n---\n%s", a, b)
	}
}
