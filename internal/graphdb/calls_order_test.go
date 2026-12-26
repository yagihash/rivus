package graphdb_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/sg"
)

// Two call sites at one place (the same caller, kind and callee name) with edges each: the rows of one call site stay together, so the
// row of the unknown callees (implicit_callee_unknown) comes once for each call site, not once for each run of rows.
func TestWalkCallsUnknownRowOncePerCallSite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := graphdb.Write(path, &graphdb.Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO funcs VALUES (1,'caller','caller',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO funcs VALUES (2,'a','a',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO funcs VALUES (3,'b','b',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO callsites VALUES (10,1,NULL,5,5,0,'static','f',2,1,1)`,
		`INSERT INTO callsites VALUES (11,1,NULL,5,5,0,'static','f',2,1,1)`,
		`INSERT INTO edges VALUES (10,1,2,'implicit',2,'structure','model',NULL),(10,1,3,'implicit',2,'structure','model',NULL),(11,1,2,'implicit',2,'structure','model',NULL),(11,1,3,'implicit',2,'structure','model',NULL)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	raw.Close()
	d, err := graphdb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	unknown := map[int64]int{}
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		if e.ImplicitUnknown {
			unknown[e.CallSite]++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(unknown) != 2 || unknown[10] != 1 || unknown[11] != 1 {
		t.Errorf("rows of unknown callees by call site = %v, want one for each of the two call sites", unknown)
	}
}
