package graphdb_test

import (
	"path/filepath"
	"reflect"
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

// The IR that the Dart extractor writes for sync* functions (extractor/dart/lib/lower.dart): the body allocates what it
// yields into ("generated"), and a for-in over an Iterable is a call of Iterable.iterator with no candidate, then iter.start
// of the Iterable and iter.next in the head of the loop.
const ssPkg = "package:s/main.dart#"

func ssPos(line int) ir.Pos {
	return ir.Pos{File: "lib/main.dart", Line: line, Col: 1, Offset: line * 100}
}

func ssCall(dst []ir.LocalID, args []ir.LocalID, line int, c ir.Callee) ir.Instr {
	return ir.Instr{Op: ir.OpCall, Dsts: dst, Args: args, Pos: ssPos(line), Callee: &c}
}

// ssGen is `Iterable<int> name(int v) sync* { yield v; }`.
func ssGen(name string, line int) *ir.Func {
	return &ir.Func{
		ID: ir.FuncID(ssPkg + name), Symbol: ssPkg + name, Pos: ssPos(line),
		Params: []ir.Param{{Name: "v", Type: "dart:core#int", Class: ir.ClassNumber}},
		Locals: []ir.Local{{Name: "v", Type: "dart:core#int", Class: ir.ClassNumber}, {Class: ir.ClassContainer}, {Type: "dart:core#int", Class: ir.ClassNumber}},
		Blocks: []ir.Block{{
			Instrs: []ir.Instr{
				{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(line)},
				{Op: ir.OpAlloc, Dsts: []ir.LocalID{1}, Type: "generated", Class: ir.ClassContainer, Pos: ssPos(line)},
				{Op: ir.OpConst, Dsts: []ir.LocalID{2}, Const: &ir.Const{Kind: ir.ConstInt, Value: "0"}, Pos: ssPos(line + 1)},
				{Op: ir.OpIndexStore, Args: []ir.LocalID{1, 2, 0}, Pos: ssPos(line + 1)},
			},
			Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{1}},
		}},
		Roots: []ir.BlockID{0},
	}
}

// ssLoop is a function that takes the Iterable from first (instructions that write local 1, the Iterable, from the
// parameter 0) and loops over it at the line.
func ssLoop(name string, params []ir.Param, first []ir.Instr, line int) *ir.Func {
	locals := []ir.Local{
		{Type: "dart:core#int", Class: ir.ClassNumber},         // 0: a
		{Type: "dart:core#Iterable", Class: ir.ClassContainer}, // 1: the Iterable
		{Class: ir.ClassOther},                                 // 2: nil
		{Class: ir.ClassOther},                                 // 3: the iterator
		{Type: "dart:core#bool", Class: ir.ClassBool},          // 4, 5, 6: iter.next
		{Class: ir.ClassOther},
		{Type: "dart:core#int", Class: ir.ClassNumber},
	}
	instrs := append([]ir.Instr{{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(line)}}, first...)
	instrs = append(instrs,
		ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{2}, Const: &ir.Const{Kind: ir.ConstNil}, Pos: ssPos(line)},
		ssCall(nil, []ir.LocalID{2}, line, ir.Callee{Kind: ir.CalleeDynamic, Symbol: "dart:core#Iterable.iterator", Candidates: []ir.FuncID{}}),
		ssCall([]ir.LocalID{3}, []ir.LocalID{1}, line, ir.Callee{Kind: ir.CalleeStatic, Symbol: "iter.start"}),
	)
	return &ir.Func{
		ID: ir.FuncID(ssPkg + name), Symbol: ssPkg + name, Pos: ssPos(line - 1),
		Params: params, Locals: locals,
		Blocks: []ir.Block{
			{ID: 0, Instrs: instrs, Term: ir.Term{Kind: ir.TermJump}, Succs: []ir.Edge{{To: 1, Kind: ir.EdgeNormal}}},
			{ID: 1, Instrs: []ir.Instr{ssCall([]ir.LocalID{4, 5, 6}, []ir.LocalID{3}, line, ir.Callee{Kind: ir.CalleeStatic, Symbol: "iter.next"})},
				Term: ir.Term{Kind: ir.TermBranch, Cond: 4}, Succs: []ir.Edge{{To: 2, Kind: ir.EdgeTrue}, {To: 3, Kind: ir.EdgeFalse}}},
			{ID: 2, Term: ir.Term{Kind: ir.TermJump}, Succs: []ir.Edge{{To: 1, Kind: ir.EdgeBack}}},
			{ID: 3, Term: ir.Term{Kind: ir.TermReturn}},
		},
		Roots: []ir.BlockID{0},
	}
}

var intParam = []ir.Param{{Name: "a", Type: "dart:core#int", Class: ir.ClassNumber}}

func callGen(line int) ir.Instr {
	return ssCall([]ir.LocalID{1}, []ir.LocalID{0}, line, ir.Callee{Kind: ir.CalleeStatic, Func: ssPkg + "gen", Symbol: ssPkg + "gen"})
}

// dartRules are the built-in models: they say which methods of the SDK run the generator they are called on (runs: receiver).
func dartRules(t *testing.T) *model.Rules {
	t.Helper()
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	return model.Merge(sets...)
}

// ssCalls writes the graph of the functions and gives the lines of `rivus graph calls` of the code as "line callee" (the
// callee's name, "?" for a call with no callee, "+" after an implicit edge, "!" for a call that may call more).
func ssCalls(t *testing.T, funcs ...*ir.Func) []string {
	t.Helper()
	prog := &ir.Program{Funcs: funcs}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := graphdb.Write(path, &graphdb.Input{Graph: g, Rules: dartRules(t)}); err != nil {
		t.Fatal(err)
	}
	d, err := graphdb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var out []string
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		if strings.HasPrefix(e.Callee, "iter.") {
			return nil
		}
		to := strings.TrimPrefix(e.ToFID, ssPkg)
		switch {
		case e.ImplicitUnknown:
			to = "!"
		case to == "":
			to = "?"
		case e.Implicit:
			to += "+"
		}
		out = append(out, strings.TrimPrefix(e.Caller, ssPkg)+":"+strconv.Itoa(e.Line)+" "+to)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// The edge of a sync* function is at the loop that runs its body: over the call itself, over a local that holds the
// Iterable, over a parameter that a caller passes it to. A call whose Iterable nothing iterates has no edge.
func TestSyncStarEdgeAtTheLoop(t *testing.T) {
	gen := ssGen("gen", 1)
	// direct: for (x in gen(a)); local: final it = gen(a); for (x in it)
	direct := ssLoop("direct", intParam, []ir.Instr{callGen(11)}, 11)
	local := ssLoop("local", intParam, []ir.Instr{callGen(20), {Op: ir.OpCopy, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{1}, Pos: ssPos(20)}}, 21)
	// consume(Iterable it) loops over its parameter; passed(a) => consume(gen(a))
	consume := ssLoop("consume", []ir.Param{{Name: "it", Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		[]ir.Instr{{Op: ir.OpCopy, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Pos: ssPos(30)}}, 31)
	passed := &ir.Func{
		ID: ssPkg + "passed", Symbol: ssPkg + "passed", Pos: ssPos(40), Params: intParam,
		Locals: []ir.Local{{Type: "dart:core#int", Class: ir.ClassNumber}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(40)},
			callGen(41),
			ssCall(nil, []ir.LocalID{1}, 41, ir.Callee{Kind: ir.CalleeStatic, Func: ssPkg + "consume", Symbol: ssPkg + "consume"}),
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	// made: final it = gen(a); (not iterated); listed: gen(a).toList()
	made := &ir.Func{
		ID: ssPkg + "made", Symbol: ssPkg + "made", Pos: ssPos(50), Params: intParam,
		Locals: []ir.Local{{Type: "dart:core#int", Class: ir.ClassNumber}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(50)},
			callGen(51),
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
	listed := &ir.Func{
		ID: ssPkg + "listed", Symbol: ssPkg + "listed", Pos: ssPos(60), Params: intParam,
		Locals: []ir.Local{{Type: "dart:core#int", Class: ir.ClassNumber}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}, {Type: "dart:core#List", Class: ir.ClassContainer}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(60)},
			callGen(61),
			ssCall([]ir.LocalID{2}, []ir.LocalID{1}, 61, ir.Callee{Kind: ir.CalleeDynamic, Symbol: "dart:core#Iterable.toList", Candidates: []ir.FuncID{}}),
		}, Term: ir.Term{Kind: ir.TermReturn, Values: []ir.LocalID{2}}}},
		Roots: []ir.BlockID{0},
	}
	// field: the loop over an Iterable that is read from a field is not known
	field := ssLoop("field", []ir.Param{{Name: "h", Type: "package:s/main.dart#Holder", Class: ir.ClassPointer}},
		[]ir.Instr{{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Field: "items", Pos: ssPos(70)}}, 71)

	got := ssCalls(t, gen, direct, local, consume, passed, made, listed, field)
	want := []string{
		"consume:31 gen+",   // the loop over the parameter, which passed gives the Iterable of gen
		"direct:11 gen+",    // the loop over the call: the call has no edge of its own
		"field:71 !",        // not known: the graph has no flow layer, so the loop says it did not follow the value
		"listed:61 gen+",    // toList runs the body: the edge is at that call, and the call of gen has none
		"local:21 gen+",     // the loop over the local
		"passed:41 consume", // the call of gen that passed makes has no edge
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("calls:\n got %q\nwant %q", got, want)
	}
}
