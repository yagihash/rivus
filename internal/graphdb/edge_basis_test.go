package graphdb

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The layer and the basis of an edge follow from its kind, and the language of the caller for a call of a function value.
func TestEdgeLayerBasis(t *testing.T) {
	for _, c := range []struct {
		kind, lang, layer, basis string
	}{
		{KindStatic, "go", LayerStructure, BasisSyntax},
		{KindBuiltin, "go", LayerStructure, BasisSyntax},
		{KindInterface, "go", LayerStructure, BasisType},
		{KindInterface, "dart", LayerStructure, BasisType},
		{KindValue, "go", LayerStructure, BasisValue},
		{KindValue, "rust", LayerStructure, BasisValue},
		{KindValue, "dart", LayerStructure, BasisType},
		{KindImplicit, "go", LayerStructure, BasisModel},
		{KindContext, "dart", LayerFlow, BasisFlow},
	} {
		layer, basis := edgeLayerBasis(c.kind, c.lang)
		if layer != c.layer || basis != c.basis {
			t.Errorf("%s/%s: layer %s basis %s, want %s %s", c.kind, c.lang, layer, basis, c.layer, c.basis)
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
	if info.SchemaVersion != 6 || info.SourceHash != "abc" {
		t.Errorf("info = %+v, want schema 6 and the input hash abc", info)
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
