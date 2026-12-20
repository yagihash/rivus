package graphdb_test

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

const holderType ir.TypeID = "package:s/main.dart#Holder"

// ssHolder is `class Holder { final Iterable<int> items; Holder(this.items); }`: the constructor stores its parameter into the field.
func ssHolder(typ ir.TypeID, line int) *ir.Func {
	return &ir.Func{
		ID: ir.FuncID(string(typ) + ".new"), Symbol: string(typ) + ".new", Pos: ssPos(line),
		Params: []ir.Param{{Name: "self", Type: typ, Class: ir.ClassPointer}, {Name: "items", Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		Locals: []ir.Local{{Type: typ, Class: ir.ClassPointer}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(line)},
			{Op: ir.OpParam, Dsts: []ir.LocalID{1}, Index: 1, Pos: ssPos(line)},
			{Op: ir.OpFieldStore, Args: []ir.LocalID{0, 1}, Field: "items", Pos: ssPos(line)},
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
}

// ssMake is `make(a) { Holder(gen(a)); }` for the class: the Iterable of gen goes into the field of a new object.
func ssMake(name string, typ ir.TypeID, line int) *ir.Func {
	return &ir.Func{
		ID: ir.FuncID(ssPkg + name), Symbol: ssPkg + name, Pos: ssPos(line), Params: intParam,
		Locals: []ir.Local{{Type: "dart:core#int", Class: ir.ClassNumber}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}, {Type: typ, Class: ir.ClassPointer}},
		Blocks: []ir.Block{{Instrs: []ir.Instr{
			{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(line)},
			callGen(line + 1),
			{Op: ir.OpAlloc, Dsts: []ir.LocalID{2}, Type: typ, Class: ir.ClassPointer, Pos: ssPos(line + 2)},
			ssCall(nil, []ir.LocalID{2, 1}, line+2, ir.Callee{Kind: ir.CalleeStatic, Func: ir.FuncID(string(typ) + ".new"), Symbol: string(typ) + ".new"}),
		}, Term: ir.Term{Kind: ir.TermReturn}}},
		Roots: []ir.BlockID{0},
	}
}

// ssHeldLoop is `loop(Holder h) { for (x in h.items); }`.
func ssHeldLoop(name string, typ ir.TypeID, line int) *ir.Func {
	f := ssLoop(name, []ir.Param{{Name: "h", Type: typ, Class: ir.ClassPointer}},
		[]ir.Instr{{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Field: "items", Pos: ssPos(line)}}, line+1)
	f.Locals[0] = ir.Local{Type: typ, Class: ir.ClassPointer}
	return f
}

// An Iterable that an object holds in a field is followed through the field: the loop over the field's value has the edge to the
// generator that the constructor was given, and the call that made it has none. When another class has a field of the same name
// the value is not told apart from it: the loop says it may call more, and the call keeps its edge.
func TestSyncStarEdgeThroughAField(t *testing.T) {
	got := ssCalls(t, ssGen("gen", 1), ssHolder(holderType, 10), ssMake("make", holderType, 20), ssHeldLoop("loop", holderType, 30))
	want := []string{
		"loop:31 gen+",       // the loop over the field: the Iterable of gen that the constructor stored
		"make:22 Holder.new", // the constructor call is an edge as any
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("calls:\n got %q\nwant %q", got, want)
	}

	other := ir.TypeID("package:s/main.dart#Other")
	got = ssCalls(t, ssGen("gen", 1), ssHolder(holderType, 10), ssHolder(other, 15), ssMake("make", holderType, 20), ssHeldLoop("loop", holderType, 30))
	want = []string{
		"loop:31 !", // an object of another type has a field of that name: it may call more
		"loop:31 gen+",
		"make:21 gen", // the call keeps its edge: the Iterable may be iterated where the project does not show
		"make:22 Holder.new",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("with a field of the same name in another class:\n got %q\nwant %q", got, want)
	}

	// no read of the field in the project: it may be read where the project is not followed (a getter of an interface), so the call keeps its edge
	got = ssCalls(t, ssGen("gen", 1), ssHolder(holderType, 10), ssMake("make", holderType, 20))
	want = []string{
		"make:21 gen",
		"make:22 Holder.new",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("with no read of the field:\n got %q\nwant %q", got, want)
	}
}

// ssViaInterface is `f(Holder h[, Iterable it]) { h.items; }` (a getter call) or `{ h.items = it; }` (a setter call) of an interface
// that Holder implements: the field is reached by a call, not by a field_load or a field_store.
func ssViaInterface(name string, set bool, line int) *ir.Func {
	f := &ir.Func{
		ID: ir.FuncID(ssPkg + name), Symbol: ssPkg + name, Pos: ssPos(line),
		Params: []ir.Param{{Name: "h", Type: holderType, Class: ir.ClassPointer}},
		Locals: []ir.Local{{Type: holderType, Class: ir.ClassPointer}, {Type: "dart:core#Iterable", Class: ir.ClassContainer}},
		Roots:  []ir.BlockID{0},
	}
	callee := ir.Callee{Kind: ir.CalleeDynamic, Symbol: "package:s/main.dart#Reader.items", Candidates: []ir.FuncID{}}
	instrs := []ir.Instr{{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0, Pos: ssPos(line)}}
	if set {
		f.Params = append(f.Params, ir.Param{Name: "it", Type: "dart:core#Iterable", Class: ir.ClassContainer})
		f.Locals = append(f.Locals, ir.Local{Class: ir.ClassOther})
		instrs = append(instrs, ir.Instr{Op: ir.OpParam, Dsts: []ir.LocalID{1}, Index: 1, Pos: ssPos(line)},
			ssCall([]ir.LocalID{2}, []ir.LocalID{0, 1}, line+1, callee)) // the extractor gives the setter's call a result local too
	} else {
		instrs = append(instrs, ssCall([]ir.LocalID{1}, []ir.LocalID{0}, line+1, callee))
	}
	f.Blocks = []ir.Block{{Instrs: instrs, Term: ir.Term{Kind: ir.TermReturn}}}
	return f
}

// A field that is also read by a getter call (through an interface) is read where the loops of the project do not show: the call that
// made the Iterable keeps its edge.
func TestSyncStarFieldReadByGetterCallKeepsEdge(t *testing.T) {
	got := ssCalls(t, ssGen("gen", 1), ssHolder(holderType, 10), ssMake("make", holderType, 20), ssHeldLoop("loop", holderType, 30), ssViaInterface("peek", false, 40))
	for _, c := range got {
		if c == "make:21 gen" {
			return
		}
	}
	t.Errorf("the call of gen has no edge though the field is read through a getter call: %q", got)
}

// A value stored through a setter call is not followed: the read of the field says it may come from elsewhere.
func TestSyncStarFieldStoredBySetterCallIsUnknown(t *testing.T) {
	got := ssCalls(t, ssGen("gen", 1), ssHolder(holderType, 10), ssMake("make", holderType, 20), ssHeldLoop("loop", holderType, 30), ssViaInterface("poke", true, 40))
	for _, c := range got {
		if c == "loop:31 !" {
			return
		}
	}
	t.Errorf("the loop does not say it may call more though the field is also set through a setter call: %q", got)
}
