package taint

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// A row that hands out an element says on the finding what it says of itself, also where only the object behind the slot
// carries the field that is read (a result of no class).
func TestDartElementOfNoClassKeepsTheNotesOfTheRow(t *testing.T) {
	const pkg = "package:p/a.dart#"
	call := func(dst []ir.LocalID, sym string, args ...ir.LocalID) ir.Instr {
		return ir.Instr{Op: ir.OpCall, Dsts: dst, Args: args, Callee: &ir.Callee{Kind: ir.CalleeStatic, Symbol: pkg + sym}}
	}
	// func makes builds a function of one block, whose locals are made with local.
	makes := func(name string, params []ir.LocalID, s *dartShape, instrs ...ir.Instr) *ir.Func {
		var head []ir.Instr
		var ps []ir.Param
		for i, p := range params {
			head = append(head, ir.Instr{Op: ir.OpParam, Dsts: []ir.LocalID{p}, Index: i})
			ps = append(ps, ir.Param{Name: "p", Type: s.locals[p].Type, Class: s.locals[p].Class})
		}
		s.blocks = []ir.Block{{ID: 0, Instrs: append(head, instrs...), Term: ir.Term{Kind: ir.TermReturn}}}
		f := s.fn(pkg + name)
		f.Params, f.Entry = ps, name == "main"
		return f
	}
	local := func(s *dartShape, typ ir.TypeID, class ir.TypeClass) ir.LocalID {
		s.locals = append(s.locals, ir.Local{Type: typ, Class: class})
		return ir.LocalID(len(s.locals) - 1)
	}
	static := func(name string, args ...ir.LocalID) ir.Instr {
		in := call(nil, name, args...)
		in.Callee.Func = ir.FuncID(pkg + name)
		return in
	}
	// read(x): sink(x.a)
	r := &dartShape{}
	x := local(r, "dynamic", ir.ClassOther)
	field := local(r, "dart:core#String", ir.ClassString)
	read := makes("read", []ir.LocalID{x}, r,
		ir.Instr{Op: ir.OpFieldLoad, Dsts: []ir.LocalID{field}, Args: []ir.LocalID{x}, Field: "a"},
		call(nil, "sink", field))
	// each(l): read(pick(l))
	e := &dartShape{}
	l := local(e, "dart:core#List", ir.ClassContainer)
	picked := local(e, "dynamic", ir.ClassOther)
	each := makes("each", []ir.LocalID{l}, e, call([]ir.LocalID{picked}, "pick", l), static("read", picked))
	// main: each([P(a: source())])
	m := &dartShape{}
	v := local(m, "dart:core#String", ir.ClassString)
	obj := local(m, pkg+"P", ir.ClassPointer)
	list := local(m, "dart:core#List", ir.ClassContainer)
	zero := local(m, "dart:core#int", ir.ClassNumber)
	main := makes("main", nil, m,
		call([]ir.LocalID{v}, "source"),
		ir.Instr{Op: ir.OpAlloc, Dsts: []ir.LocalID{obj}, Type: pkg + "P", Class: ir.ClassPointer},
		ir.Instr{Op: ir.OpFieldStore, Args: []ir.LocalID{obj, v}, Field: "a"},
		ir.Instr{Op: ir.OpAlloc, Dsts: []ir.LocalID{list}, Type: "dart:core#List", Class: ir.ClassContainer},
		ir.Instr{Op: ir.OpConst, Dsts: []ir.LocalID{zero}, Const: &ir.Const{Kind: "int", Value: "0"}},
		ir.Instr{Op: ir.OpIndexStore, Args: []ir.LocalID{list, zero, obj}},
		static("each", list))
	prog := &ir.Program{Funcs: []*ir.Func{main, each, read}}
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
model: user/pick
language: dart
entries:
  - function: package:p/a.dart#source
    value_from:
      - {at: result, label: http.request}
  - function: package:p/a.dart#sink
    used_as:
      - {at: args, label: migrated/sink.test}
  - function: package:p/a.dart#pick
    moves:
      - from: arg0[]
        to: result
        approximate: only sometimes the element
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
	if len(res.Findings) != 1 {
		t.Fatalf("%d findings, want 1", len(res.Findings))
	}
	if !slices.ContainsFunc(res.Findings[0].Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindModelApproximation }) {
		t.Errorf("no %s on the finding", KindModelApproximation)
	}
}
