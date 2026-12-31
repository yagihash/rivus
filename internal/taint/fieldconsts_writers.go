package taint

import (
	"go/token"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A field holds only the constants of its stores when nothing else writes it. What else may write it:
//   - a store through its address (poisoned);
//   - reflection, unsafe and code whose body is not read (Go: TypeInfo.Writes, told by the extractor, which knows the underlying
//     types; Dart: an object given to a call that is neither read nor of the SDK, or to dart:mirrors);
//   - the code that uses a library, which may set a public field of any value it is handed, whatever the type is named.
// A file read into an object by the program's own code (fromJson) stores what it read, and that is a store that is not a constant.

// goFieldSet is the constants of the field of a Go struct: what the stores write, and the zero value, which any value made
// without naming the field holds.
func (c *fieldConsts) goFieldSet(typ, field string, depth int) constSet {
	ti := c.goTypes[typ]
	if ti == nil || ti.Writes != ir.WritesSealed || c.poisoned[field] || c.goAddressed[fieldKey{typ, field}] || c.writtenOutside(ir.LangGo, field) {
		return constTop
	}
	var declared *ir.FieldInfo
	for i := range ti.Fields {
		if ti.Fields[i].Name == field {
			declared = &ti.Fields[i]
		}
	}
	if declared == nil {
		return constTop
	}
	out := constSet{m: map[string]struct{}{}}
	for _, v := range c.goStores[fieldKey{typ, field}] {
		out = out.union(c.valueSet(v, depth, nil))
		if out.top {
			return out
		}
	}
	zero, ok := goZero(string(declared.Type), out)
	if !ok {
		return constTop
	}
	return out.union(constSet{m: map[string]struct{}{zero: {}}})
}

// goZero is the zero value, as a constant of a set, of a field of the type. The underlying type of a named type is not in the IR:
// the kind of what is stored tells it, when all of it is of one kind.
func goZero(typ string, stored constSet) (string, bool) {
	zeros := map[string]string{"bool": "bool:false", "string": "string:", "int": "int:0", "nil": "nil"}
	switch {
	case typ == "bool" || typ == "string":
		return zeros[typ], true
	case typ == "int" || typ == "int8" || typ == "int16" || typ == "int32" || typ == "int64" || typ == "uint" ||
		typ == "uint8" || typ == "uint16" || typ == "uint32" || typ == "uint64" || typ == "uintptr" || typ == "byte" || typ == "rune":
		return zeros["int"], true
	case strings.HasPrefix(typ, "*") || strings.HasPrefix(typ, "[]") || strings.HasPrefix(typ, "map["):
		return zeros["nil"], true
	}
	kind := ""
	for k := range stored.m {
		t, _, _ := strings.Cut(k, ":")
		if kind != "" && kind != t {
			return "", false
		}
		kind = t
	}
	z, ok := zeros[kind]
	return z, ok
}

// writtenOutside says whether code that uses the program as a library may write the field: there is no place where the program
// starts, and the field is public (Go exports an upper-case name, Dart hides one that begins with "_"). The name of the type
// does not matter: an exported function may hand out a value of an unexported one.
func (c *fieldConsts) writtenOutside(lang ir.Lang, field string) bool {
	if c.starts {
		return false
	}
	if lang == ir.LangDart {
		return !strings.HasPrefix(field, "_")
	}
	return token.IsExported(field)
}

// openToUnread marks the classes that a Dart call gives to code that may write their fields: a function that is not read and
// is not of the SDK (which knows no class of the program), or dart:mirrors. A symbol without a library is an operation of the
// extractor's own (iter.start). What is called is not given: the function value of a call of a value, and the receiver of a
// call on a dynamic one (a class of the program that has the method is among the candidates). A constant, a bool, a string
// and a number hold no object.
func (c *fieldConsts) openToUnread(in *sg.Instr) {
	if in.Static != nil || len(in.CandidateFns) > 0 || in.Callee == nil {
		return
	}
	args := in.Args
	if in.Callee.Kind == ir.CalleeValue {
		args = in.CallArgs()
	}
	switch sym := in.Callee.Symbol; {
	case strings.HasPrefix(sym, "dart:core#dynamic."):
		args = in.Args[min(1, len(in.Args)):]
	case sym == "" || strings.HasPrefix(sym, "dart:mirrors"):
	case strings.HasPrefix(sym, "dart:") || !strings.Contains(sym, "#"):
		return
	}
	for _, a := range args {
		if a == nil || a.Kind == sg.KConst || a.Class == ir.ClassBool || a.Class == ir.ClassString || a.Class == ir.ClassNumber {
			continue
		}
		c.open(string(a.Type))
	}
}

// open marks a type whose value unread code is given. The IR names a type without its type arguments, so a type that may hold
// an object of any class (dynamic, Object, a function, a type of the SDK such as List) opens every class.
func (c *fieldConsts) open(typ string) {
	switch typ {
	case "dart:core#bool", "dart:core#int", "dart:core#double", "dart:core#num", "dart:core#String", "dart:core#Null":
		return // holds no object of the program, and is not marked: closeOpened must not queue it
	case "", "dynamic", "Function":
		c.openedAll = true
	}
	c.openedAll = c.openedAll || strings.HasPrefix(typ, "dart:")
	c.opened[typ] = true
}

// closeOpened opens the subtypes of an opened class, which a value of it may be, and what the fields of an opened class (its
// own and the inherited) hold.
func (c *fieldConsts) closeOpened() {
	sup, sub := superSubEdges(c.prog.IR)
	work := make([]string, 0, len(c.opened))
	for t := range c.opened {
		work = append(work, t)
	}
	for len(work) > 0 && !c.openedAll {
		t := work[len(work)-1]
		work = work[:len(work)-1]
		var next []string
		for x := range reach(t, sub) {
			next = append(next, x)
			for s := range reach(x, sup) {
				if ti := c.goTypes[s]; ti != nil {
					for _, f := range ti.Fields {
						next = append(next, string(f.Type))
					}
				}
			}
		}
		for _, x := range next {
			if !c.opened[x] {
				c.open(x)
				if c.opened[x] {
					work = append(work, x)
				}
			}
		}
	}
}

// isOpened says whether unread code is given an object of one of the types.
func (c *fieldConsts) isOpened(types []string) bool {
	return c.openedAll || slices.ContainsFunc(types, func(t string) bool { return c.opened[t] })
}
