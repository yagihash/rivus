package taint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// A flow with same_shape from the elements of an argument to the elements of a result keeps the fields of an element apart, and
// takes what the argument holds outside its element cells for any element, whole. So it does with what an element that is a Future of
// the program holds in its fields.
func TestSameShapeOfElements(t *testing.T) {
	const pkg = "package:p/a.dart#"
	for _, c := range []struct {
		name  string
		lazy  bool   // the object is on the argument itself, not in an element of it
		read  string // the field read of the element taken out
		held  bool   // the element is a Future of the program that holds the object in a field
		found bool
	}{
		{"element", false, "a", false, true},
		{"other field of the element", false, "b", false, false},
		{"outside the elements", true, "a", false, true},
		{"other field outside the elements", true, "b", false, true},
		{"held by a Future of the program", false, "a", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &dartShape{}
			local := func(typ ir.TypeID, class ir.TypeClass) ir.LocalID {
				s.locals = append(s.locals, ir.Local{Type: typ, Class: class})
				return ir.LocalID(len(s.locals) - 1)
			}
			call := func(dst []ir.LocalID, sym string, args ...ir.LocalID) ir.Instr {
				return ir.Instr{Op: ir.OpCall, Dsts: dst, Args: args, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: pkg + sym}}
			}
			v := local("dart:core#String", ir.ClassString)
			put := local(pkg+"P", ir.ClassPointer)
			list := local("dart:core#List", ir.ClassContainer)
			zero := local("dart:core#int", ir.ClassNumber)
			moved := local("dart:core#List", ir.ClassContainer)
			got := local(pkg+"P", ir.ClassPointer)
			field := local("dart:core#String", ir.ClassString)
			// a lazy source holds the object on itself, not in an element
			into := ir.Instr{Op: ir.OpIndexStore, Args: []ir.LocalID{list, zero, put}}
			var wrap []ir.Instr
			if c.held {
				w := local(pkg+"W", ir.ClassPointer)
				wrap = []ir.Instr{
					{Op: ir.OpAlloc, Dsts: []ir.LocalID{w}, Type: pkg + "W", Class: ir.ClassPointer},
					{Op: ir.OpFieldStore, Args: []ir.LocalID{w, put}, Field: "inner"},
				}
				into.Args[2] = w
			}
			if c.lazy {
				into = ir.Instr{Op: ir.OpStore, Args: []ir.LocalID{list, put}}
			}
			head := []ir.Instr{
				call([]ir.LocalID{v}, "source"),
				{Op: ir.OpAlloc, Dsts: []ir.LocalID{list}, Type: "dart:core#List", Class: ir.ClassContainer},
				{Op: ir.OpConst, Dsts: []ir.LocalID{zero}, Const: &ir.Const{Kind: "int", Value: "0"}},
				{Op: ir.OpAlloc, Dsts: []ir.LocalID{put}, Type: pkg + "P", Class: ir.ClassPointer},
				{Op: ir.OpFieldStore, Args: []ir.LocalID{put, v}, Field: "a"},
			}
			head = append(append(head, wrap...), into)
			s.blocks = []ir.Block{{ID: 0, Term: ir.Term{Kind: ir.TermReturn}, Instrs: append(head,
				call([]ir.LocalID{moved}, "move", list),
				ir.Instr{Op: ir.OpIndexLoad, Dsts: []ir.LocalID{got}, Args: []ir.LocalID{moved, zero}},
				ir.Instr{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{field}, Args: []ir.LocalID{got}, Field: c.read},
				call(nil, "sink", field),
			)}}
			main := s.fn(pkg + "main")
			main.Entry = true
			prog := &ir.Program{Funcs: []*ir.Func{main}, Types: []ir.TypeInfo{
				{ID: pkg + "W", Supers: []ir.TypeID{"dart:async#Future"}, Fields: []ir.FieldInfo{{Name: "inner"}}},
			}}
			if err := prog.Validate(); err != nil {
				t.Fatal(err)
			}
			g, err := sg.Build(ir.MemSource(prog))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			write := func(name, text string) string {
				p := filepath.Join(dir, name)
				if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
				return p
			}
			rules := testutil.Layered(t, nil, write("rules.yaml", `
model: user/move
language: dart
entries:
  - function: package:p/a.dart#source
    value_from:
      - {at: result, label: http.request}
  - function: package:p/a.dart#sink
    used_as:
      - {at: args, label: migrated/sink.test}
  - function: package:p/a.dart#move
    moves:
      - {from: "arg0[]", to: "result[]", same_shape: true}
labels:
  used_as:
    - means: a sink of test
      name: migrated/sink.test
`), write("pairs.yaml", `
rules:
  - rule: test
    pairs:
      - pair: input
        value_from:
          - {label: '*'}
        used_as:
          - {label: migrated/sink.test}
`))
			res := New(g, ir.NewStreamTexts(prog), sites.Enumerate(ir.MemSource(prog), ir.NewStreamTexts(prog), rules), rules, Options{}).Run()
			if found := len(res.Findings) != 0; found != c.found {
				t.Errorf("finding: %v, want %v", found, c.found)
			}
		})
	}
}
