package taint

import (
	"strings"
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

// The same cells at the place that asks: what an interface cell points to is looked up, a pointer cell's own pointee is left
// to the ways of any pointer, and what only a copy of the cell or a setter says is found in either.
func TestHeldBehindElemAsksTheCellsType(t *testing.T) {
	prog := &ir.Program{Types: []ir.TypeInfo{
		{ID: "p.dir", Fields: []ir.FieldInfo{{Name: "ents", Type: "[]p.ent"}}},
		{ID: "p.ent", Fields: []ir.FieldInfo{{Name: "node", Type: "p.Node"}, {Name: "ptr", Type: "*p.ent"}}},
	}}
	root, held := own(&sg.Value{Type: "*p.dir"}), Loc{own(&sg.Value{Type: "*p.file"}), ""}
	for _, c := range []struct {
		cell, by string
		want     int
	}{
		{"/ents/*/[0]/node", "own", 1},
		{"/ents/*/[0]/node", "append", 1},
		{"/ents/*/[0]/node", "copy", 1},
		{"/ents/*/[0]/ptr", "own", 0},
		{"/ents/*/[0]/ptr", "append", 1},
		{"/ents/*/[0]/ptr", "copy", 1},
	} {
		s := &state{eng: &Engine{prog: &sg.Program{IR: prog}, opts: DefaultOptions()}, fn: &sg.Func{}, isGo: true}
		cell := Loc{root, c.cell}
		switch c.by {
		case "own":
			s.ptrAlias = map[Loc]map[Loc]struct{}{cell: {held: {}}}
		case "append":
			s.elemHeld = map[Loc][]Loc{cell: {held}}
		case "copy": // the element is a copy, said for every element, of a value that holds the pointer
			from := own(&sg.Value{Type: "p.ent"})
			field := strings.TrimPrefix(c.cell, "/ents/*/[0]")
			s.copyOf = map[Loc][]Loc{{root, "/ents/*/[]"}: {{from, ""}}}
			s.ptrAlias = map[Loc]map[Loc]struct{}{{from, field}: {held: {}}}
		}
		if got := s.heldBehindElem(Loc{root, c.cell + "/*/x"}); len(got) != c.want {
			t.Errorf("heldBehindElem below %s (by %s) = %v, want %d places", c.cell, c.by, got, c.want)
		}
	}
}
