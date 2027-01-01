package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write through a pointer in a cell of an element is looked up among what interface values refer to only where the
// cell may hold an interface value.
func TestMayHoldInterface(t *testing.T) {
	field := func(name, typ string) ir.FieldInfo { return ir.FieldInfo{Name: name, Type: ir.TypeID(typ)} }
	prog := &ir.Program{
		Types: []ir.TypeInfo{
			{ID: "p.tree", NoInterface: true, Fields: []ir.FieldInfo{field("kids", "p.kids"), field("methods", "*p.methods")}},
			{ID: "p.methods", NoInterface: true, Fields: []ir.FieldInfo{field("get", "*p.route")}},
			{ID: "p.dir", Fields: []ir.FieldInfo{
				field("ents", "[]p.ent"), field("ptrs", "[]*p.ent"), field("nodes", "p.nodes"), field("named", "map[string]p.ent"),
				field("other", "p.Unlisted"), field("byName", "p.byName"), field("tree", "*p.tree"),
			}},
			{ID: "p.ent", Fields: []ir.FieldInfo{field("node", "p.Node"), field("v", "any"), field("ptr", "*p.ent")}},
		},
		NamedTypes: []ir.TypeAlias{{Name: "p.kids", Target: "[]*p.tree"}, {Name: "p.nodes", Target: "[]p.Node"}},
	}
	s := &state{eng: &Engine{prog: &sg.Program{IR: prog}}, isGo: true}
	root := func(typ string) Root { return own(&sg.Value{Type: ir.TypeID(typ)}) }
	for _, c := range []struct {
		root, path string
		want       bool
	}{
		{"*p.dir", "/ents/*/[0]/node", true},
		{"*p.dir", "/ents/*/[]/v", true},
		{"*p.dir", "/ents/*/[0]/ptr", false},
		{"*p.dir", "/ents/[0]/ptr", false}, // the "*" of the slice need not be said
		{"*p.dir", "/ptrs/*/[0]", false},
		{"*p.dir", "/ptrs/*/[0]/*/node", true},
		{"*p.dir", "/ptrs/*/[0]/node", true},
		{"*p.dir", "/nodes/*/[0]", true}, // a named slice of interfaces
		{"*p.dir", "/nodes", false},
		{"*p.dir", "/named/*/[]/node", true},
		// what the types do not tell
		{"*p.dir", "/other/x", true},
		{"*p.dir", "/byName/*/[]", true},
		{"*p.dir", "/ents/*/[0]/node/*/x", true},
		{"p.Unlisted", "/x", true},
		{"", "/x", true},
		// no interface value is below a tree, in a path that the types have and in one that was cut and went on
		{"*p.tree", "/kids/*/[0]", false},
		{"*p.tree", "/kids/*/[0]/*/methods", false},
		{"*p.tree", "/kids/*/[0]/*/kids/methods", false},
		{"*p.dir", "/tree/*/methods/*/[0]/x", false},
		{"*p.tree", "/methods/cap:x", true},     // what a closure captured has no type here
		{"*p.dir", "/ents/*/[0]/methods", true}, // cut, and below a struct that may hold one
	} {
		if got := s.mayHoldInterface(Loc{root(c.root), c.path}); got != c.want {
			t.Errorf("mayHoldInterface(%q, %q) = %v, want %v", c.root, c.path, got, c.want)
		}
	}
}

// The same cells at the place that asks: what an interface cell points to is looked up, what a pointer cell points to is
// left to the ways of any pointer, and what a setter appended is found in either.
func TestHeldBehindElemAsksTheCellsType(t *testing.T) {
	prog := &ir.Program{Types: []ir.TypeInfo{
		{ID: "p.dir", Fields: []ir.FieldInfo{{Name: "ents", Type: "[]p.ent"}}},
		{ID: "p.ent", Fields: []ir.FieldInfo{{Name: "node", Type: "p.Node"}, {Name: "ptr", Type: "*p.ent"}}},
	}}
	root, held := own(&sg.Value{Type: "*p.dir"}), Loc{own(&sg.Value{Type: "*p.file"}), ""}
	for _, c := range []struct {
		cell     string
		appended bool
		want     int
	}{
		{"/ents/*/[0]/node", false, 1},
		{"/ents/*/[0]/node", true, 1},
		{"/ents/*/[0]/ptr", false, 0},
		{"/ents/*/[0]/ptr", true, 1},
	} {
		s := &state{eng: &Engine{prog: &sg.Program{IR: prog}, opts: DefaultOptions()}, fn: &sg.Func{}, isGo: true}
		cell := Loc{root, c.cell}
		if c.appended {
			s.elemHeld = map[Loc][]Loc{cell: {held}}
		} else {
			s.ptrAlias = map[Loc]map[Loc]struct{}{cell: {held: {}}}
		}
		if got := s.heldBehindElem(Loc{root, c.cell + "/*/x"}); len(got) != c.want {
			t.Errorf("heldBehindElem below %s (appended %v) = %v, want %d places", c.cell, c.appended, got, c.want)
		}
	}
}
