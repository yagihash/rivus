package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A value of a type that may hold an object of any class opens every class when unread code is given it; a primitive or a
// class of the program does not.
func TestWhichTypesGivenToUnreadCodeOpenEveryClass(t *testing.T) {
	t.Parallel()
	for typ, want := range map[string]bool{
		"": true, "dynamic": true, "Function": true, "dart:core#Object": true, "dart:core#List": true, "dart:async#Future": true,
		"dart:core#bool": false, "dart:core#int": false, "dart:core#double": false, "dart:core#num": false,
		"dart:core#String": false, "dart:core#Null": false, "package:a/a.dart#A": false,
	} {
		c := &fieldConsts{opened: map[string]bool{}}
		c.open(typ)
		if c.openedAll != want {
			t.Errorf("open(%q): every class opened = %v, want %v", typ, c.openedAll, want)
		}
	}
}

// Opening a class opens what its fields hold, and ends on a field that holds no object.
func TestOpeningAClassOpensWhatItsFieldsHold(t *testing.T) {
	t.Parallel()
	c := &fieldConsts{
		prog:   &sg.Program{IR: &ir.Program{Types: []ir.TypeInfo{{ID: "A", Supers: []ir.TypeID{"Base"}}, {ID: "B"}}}},
		opened: map[string]bool{},
		goTypes: map[string]*ir.TypeInfo{
			"A":    {Fields: []ir.FieldInfo{{Name: "ok", Type: "dart:core#bool"}, {Name: "b", Type: "B"}}},
			"Base": {Fields: []ir.FieldInfo{{Name: "name", Type: "dart:core#String"}}},
		},
	}
	c.open("Base")
	c.closeOpened()
	if c.openedAll || !c.opened["A"] || !c.opened["B"] {
		t.Errorf("opened = %v (every class: %v), want Base, its subtype A and the B that A holds", c.opened, c.openedAll)
	}
}

// What is called is not given to the code, and neither is a value that holds no object.
func TestWhatACallToUnreadCodeGivesIt(t *testing.T) {
	t.Parallel()
	object := &sg.Value{Kind: sg.KResult, Type: "package:a/a.dart#A", Class: ir.ClassPointer}
	called := &sg.Value{Kind: sg.KResult, Class: ir.ClassOther}
	constant := &sg.Value{Kind: sg.KConst}
	text := &sg.Value{Kind: sg.KResult, Class: ir.ClassString}
	for name, callee := range map[string]ir.Callee{
		"a function value": {Kind: ir.CalleeValue},
		"a dynamic call":   {Kind: ir.CalleeStatic, Symbol: "dart:core#dynamic.invoke"},
	} {
		c := &fieldConsts{opened: map[string]bool{}}
		c.openToUnread(&sg.Instr{Op: ir.OpCall, Callee: &callee, Args: []*sg.Value{called, constant, text, object}})
		if c.openedAll || len(c.opened) != 1 || !c.opened["package:a/a.dart#A"] {
			t.Errorf("%s: opened = %v (every class: %v), want the object only", name, c.opened, c.openedAll)
		}
	}
}
