package graphdb

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// edgeProgram is a Go function that calls the other kinds of function (static, interface, value, a standard-library function that
// calls one of the project's, and a value call the analysis followed) and a Dart function that calls a function value.
func edgeProgram(t *testing.T) *sg.Program {
	t.Helper()
	pos := func(l int) ir.Pos { return ir.Pos{File: "main.go", Line: l, Col: 1, Offset: l * 10} }
	call := func(l int, c ir.Callee) ir.Instr {
		return ir.Instr{Op: ir.OpCall, Pos: pos(l), Callee: &c}
	}
	recvCall := func(l int, c ir.Callee) ir.Instr {
		in := call(l, c)
		in.Args = []ir.LocalID{0}
		return in
	}
	leaf := func(id string) *ir.Func {
		return &ir.Func{ID: ir.FuncID(id), Symbol: id, Pos: pos(1), Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0}}
	}
	fn := func(id string, instrs ...ir.Instr) *ir.Func {
		return &ir.Func{ID: ir.FuncID(id), Symbol: id, Pos: pos(1), Locals: []ir.Local{{Class: ir.ClassOther}}, Blocks: []ir.Block{{Instrs: instrs, Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0}}
	}
	prog := &ir.Program{Funcs: []*ir.Func{
		fn("p.main",
			call(2, ir.Callee{Kind: ir.CalleeStatic, Func: "p.helper", Symbol: "p.helper"}),
			recvCall(3, ir.Callee{Kind: ir.CalleeDynamic, Symbol: "p.I.M", Recv: true, Candidates: []ir.FuncID{"p.implA", "p.implB"}}),
			recvCall(4, ir.Callee{Kind: ir.CalleeValue, ValueCands: []ir.ValueCand{{ID: "p.helper", Symbol: "p.helper"}}}),
			call(5, ir.Callee{Kind: ir.CalleeStatic, Func: "fmt.Println", Symbol: "fmt.Println", Implicit: []ir.FuncID{"p.implA"}}),
			recvCall(6, ir.Callee{Kind: ir.CalleeValue, ImplicitUnknown: true}),
		),
		leaf("p.helper"), leaf("p.implA"), leaf("p.implB"),
		fn("package:d/main.dart#run",
			recvCall(2, ir.Callee{Kind: ir.CalleeValue, ValueCands: []ir.ValueCand{{ID: "package:d/main.dart#cb", Symbol: "package:d/main.dart#cb"}}})),
		leaf("package:d/main.dart#cb"),
	}}
	g, err := sg.Build(ir.MemSource(prog))
	if err != nil {
		t.Fatal(err)
	}
	// the call that the analysis followed to a function that the call itself does not name
	for _, f := range g.Funcs {
		if f.ID != "p.main" {
			continue
		}
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Pos.Line == 6 {
					in.FoundCallees = []ir.FuncID{"p.implB"}
				}
			}
		}
	}
	return g
}

type edgeRow struct{ Caller, Callee, Kind, Layer, Basis string }

func edgeRows(t *testing.T, path string) []edgeRow {
	t.Helper()
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	rows, err := d.db.Query(`SELECT f.fid, t.fid, e.kind, e.layer, e.basis FROM edges e JOIN funcs f ON f.id = e.from_func JOIN funcs t ON t.id = e.to_func ORDER BY e.rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []edgeRow
	for rows.Next() {
		var r edgeRow
		if err := rows.Scan(&r.Caller, &r.Callee, &r.Kind, &r.Layer, &r.Basis); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// Each kind of edge is written with the layer and the basis it stands on, and read back.
func TestEdgeLayerBasisWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: edgeProgram(t), Meta: Meta{Flow: true}}); err != nil {
		t.Fatal(err)
	}
	got := map[string]edgeRow{}
	for _, r := range edgeRows(t, path) {
		got[r.Caller+">"+r.Callee+" "+r.Kind] = r
	}
	for _, w := range []edgeRow{
		{"p.main", "p.helper", KindStatic, LayerStructure, BasisSyntax},
		{"p.main", "p.implA", KindInterface, LayerStructure, BasisType},
		{"p.main", "p.helper", KindValue, LayerStructure, BasisValue},
		{"p.main", "p.implA", KindImplicit, LayerStructure, BasisModel},
		{"p.main", "p.implB", KindContext, LayerFlow, BasisFlow},
		{"package:d/main.dart#run", "package:d/main.dart#cb", KindValue, LayerStructure, BasisType},
	} {
		if r, ok := got[w.Caller+">"+w.Callee+" "+w.Kind]; !ok || r != w {
			t.Errorf("edge %s > %s (%s): got %+v (found %v), want %+v", w.Caller, w.Callee, w.Kind, r, ok, w)
		}
	}
}

// What is written is read back: the schema version, the meta keys of version 6 and the columns of an edge.
func TestWriteReadMetaAndEdgeColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	in := &Input{
		Graph: &sg.Program{},
		Meta: Meta{
			SourceHash: "abc",
			KeyConfig:  map[string]string{"rules.builtin": "x", "flags.k": "1"},
		},
	}
	if _, err := Write(path, in); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	info, err := d.Info()
	if err != nil {
		t.Fatal(err)
	}
	if info.SchemaVersion != 11 || info.SourceHash != "abc" {
		t.Errorf("info = %+v, want schema 11 and the input hash abc", info)
	}
	if d.meta["ir_version"] != ir.SchemaVersion {
		t.Errorf("ir_version = %q, want %q", d.meta["ir_version"], ir.SchemaVersion)
	}
	if _, ok := d.meta["source_hash"]; ok {
		t.Error("the old key source_hash is still written")
	}
	// the rules hash does not move with a flag, and moves with the rules
	a := d.meta["rules_hash"]
	if a == "" || a != RulesHash(map[string]string{"rules.builtin": "x", "flags.k": "2"}) || a == RulesHash(map[string]string{"rules.builtin": "y"}) {
		t.Errorf("rules_hash %q does not depend on the rules only", a)
	}
	var n int
	if err := d.db.QueryRow(`SELECT count(*) FROM pragma_table_info('edges') WHERE name IN ('layer','basis','basis_ref')`).Scan(&n); err != nil || n != 3 {
		t.Errorf("edges has %d of the columns layer, basis, basis_ref: %v", n, err)
	}
}

// A file of the schema before 6 is refused, with the message to index again.
func TestOldSchemaRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`UPDATE meta SET value = '5' WHERE key = 'schema_version'`); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	if _, err := Open(path); err == nil {
		t.Error("a file of schema 5 was opened")
	}
}
