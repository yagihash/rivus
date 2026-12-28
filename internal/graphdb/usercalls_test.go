package graphdb_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/sg"
)

// userCallRules are model files of the user's (not the built-in), one for each language: a library function of a package that
// has no model of its own runs the function it is given.
var userCallRules = []string{`model: user/calls
language: go
entries:
- function: example.com/lib.Each
  calls: [{function_at: arg0}]
`, `model: user/dartcalls
language: dart
entries:
- function: dart:core#Box.each
  calls: [{function_at: arg0}]
`}

// userCallEdges writes the graph of the functions with the rules and gives the lines of the calls as "caller:line callee" (a "+"
// after an implicit edge, "!" for a call that may call more, "?" for none).
func userCallEdges(t *testing.T, rules *model.Rules, funcs ...*ir.Func) []string {
	t.Helper()
	g, err := sg.Build(ir.MemSource(&ir.Program{Funcs: funcs}))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := graphdb.Write(path, &graphdb.Input{Graph: g, Rules: rules}); err != nil {
		t.Fatal(err)
	}
	d, err := graphdb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var out []string
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		to := e.ToFID
		switch {
		case e.ImplicitUnknown:
			to = "!"
		case to == "":
			to = "?"
		case e.Implicit:
			to += "+"
		}
		out = append(out, e.Caller+":"+strconv.Itoa(e.Line)+" "+to)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

func userRuleSets(t *testing.T) (user, builtinOnly, none *model.Rules) {
	t.Helper()
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	all := slices.Clone(sets)
	for _, file := range userCallRules {
		all = append(all, graphdb.ModelSet(t, file))
	}
	return model.Merge(all...), model.Merge(sets...), model.Merge()
}

func userPos(file string, line int) ir.Pos {
	return ir.Pos{File: file, Line: line, Col: 1, Offset: line * 100}
}

// A row of calls in the user's own rule file draws the edge from the call of the library function to the function it is given,
// in Go; without the rule (only the built-in ones, or none: --no-builtin-rules) the call has no edge.
func TestUserCallsRowDrawsEdgeGo(t *testing.T) {
	const pkg = "example.com/app."
	cb := &ir.Func{
		ID: pkg + "f$1", Symbol: pkg + "f$1", Pos: userPos("app.go", 5),
		Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0},
	}
	f := &ir.Func{
		ID: pkg + "f", Symbol: pkg + "f", Pos: userPos("app.go", 3),
		Locals: []ir.Local{{Class: ir.ClassFunc}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{0}, Func: cb.ID, Class: ir.ClassFunc, Pos: userPos("app.go", 4)},
			{Op: ir.OpCall, Args: []ir.LocalID{0}, Pos: userPos("app.go", 6),
				Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "example.com/lib.Each", Symbol: "example.com/lib.Each"}},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	user, builtinOnly, none := userRuleSets(t)
	if got, want := userCallEdges(t, user, f, cb), []string{pkg + "f:6 " + pkg + "f$1+", pkg + "f:6 example.com/lib.Each"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with the user's rule:\n got %q\nwant %q", got, want)
	}
	for name, rules := range map[string]*model.Rules{"built-in only": builtinOnly, "no rules": none} {
		for _, e := range userCallEdges(t, rules, f, cb) {
			if strings.HasSuffix(e, pkg+"f$1+") {
				t.Errorf("%s: edge %q", name, e)
			}
		}
	}
}

// The same in Dart: Box.each of a library with no body runs the closure it is given.
func TestUserCallsRowDrawsEdgeDart(t *testing.T) {
	const pkg = "package:s/main.dart#"
	cb := &ir.Func{
		ID: pkg + "f.closure", Symbol: pkg + "f.closure", Pos: userPos("lib/main.dart", 5),
		Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0},
	}
	f := &ir.Func{
		ID: pkg + "f", Symbol: pkg + "f", Pos: userPos("lib/main.dart", 3),
		Params: []ir.Param{{Name: "b", Type: "dart:core#Box", Class: ir.ClassContainer}},
		Locals: []ir.Local{{Type: "dart:core#Box", Class: ir.ClassContainer}, {Class: ir.ClassFunc}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: userPos("lib/main.dart", 3)},
			{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: cb.ID, Class: ir.ClassFunc, Pos: userPos("lib/main.dart", 4)},
			{Op: ir.OpCall, Args: []ir.LocalID{0, 1}, Pos: userPos("lib/main.dart", 6),
				Callee: &ir.Callee{Kind: ir.CalleeDynamic, Symbol: "dart:core#Box.each", Candidates: []ir.FuncID{}}},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	user, builtinOnly, none := userRuleSets(t)
	if got, want := userCallEdges(t, user, f, cb), []string{pkg + "f:6 " + pkg + "f.closure+"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with the user's rule:\n got %q\nwant %q", got, want)
	}
	// without a row the function has no body and no model, and the analysis takes the closure to be called: the same edge
	for name, rules := range map[string]*model.Rules{"built-in only": builtinOnly, "no rules": none} {
		if got, want := userCallEdges(t, rules, f, cb), []string{pkg + "f:6 " + pkg + "f.closure+"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %q\nwant %q", name, got, want)
		}
	}
	// a row of the user's that says nothing moves is a model: no closure is called
	quiet := model.Merge(graphdb.ModelSet(t, `model: user/dartquiet
language: dart
entries:
- function: dart:core#Box.each
  moves: none
`))
	for _, e := range userCallEdges(t, quiet, f, cb) {
		if strings.HasSuffix(e, pkg+"f.closure+") {
			t.Errorf("moves none: edge %q", e)
		}
	}
}

// The function a row names may be given as `any` (a conversion to an interface at the call): the edge is drawn too.
func TestUserCallsRowDrawsEdgeGoBoxed(t *testing.T) {
	const pkg = "example.com/app."
	cb := &ir.Func{
		ID: pkg + "f$1", Symbol: pkg + "f$1", Pos: userPos("app.go", 5),
		Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0},
	}
	f := &ir.Func{
		ID: pkg + "f", Symbol: pkg + "f", Pos: userPos("app.go", 3),
		Locals: []ir.Local{{Class: ir.ClassFunc}, {Type: "any", Class: ir.ClassInterface}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{0}, Func: cb.ID, Class: ir.ClassFunc, Pos: userPos("app.go", 4)},
			{Op: ir.OpConvert, Operator: "make_interface", Args: []ir.LocalID{0}, Dsts: []ir.LocalID{1}, Class: ir.ClassInterface, Pos: userPos("app.go", 6)},
			{Op: ir.OpCall, Args: []ir.LocalID{1}, Pos: userPos("app.go", 6),
				Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "example.com/lib.Each", Symbol: "example.com/lib.Each"}},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	user, _, _ := userRuleSets(t)
	if got, want := userCallEdges(t, user, f, cb), []string{pkg + "f:6 " + pkg + "f$1+", pkg + "f:6 example.com/lib.Each"}; !reflect.DeepEqual(got, want) {
		t.Errorf("edges:\n got %q\nwant %q", got, want)
	}
}
