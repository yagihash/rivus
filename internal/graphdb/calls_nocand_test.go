package graphdb_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/sg"
)

// A call of a function value with no candidate that the analysis found a function for (implicit_unknown) has two rows: the
// call with no callee (no_candidates in `rivus graph calls`) and the row of the unknown callees (implicit_callee_unknown). Both
// say true things (nothing in the graph, and there may be more), and a reader that counts calls by rows sees two lines.
func TestWalkCallsNoCandidatesAndUnknown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := graphdb.Write(path, &graphdb.Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,entry,init,dep,exported,has_body,lang,body_hash) VALUES (1,'caller','caller',NULL,1,1,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown,found_callees) VALUES (10,1,NULL,5,5,0,'value','f',0,0,1,'caller'||char(10)||'gone')`,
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
	var got []bool // ImplicitUnknown of each row
	var found []graphdb.FoundCallee
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		if e.ToFID != "" {
			t.Errorf("row with a callee %q for a call with no edge", e.ToFID)
		}
		got = append(got, e.ImplicitUnknown)
		if e.ImplicitUnknown {
			found = e.Found
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] || !got[1] {
		t.Errorf("rows (ImplicitUnknown) = %v, want [false true]: no_candidates, then implicit_callee_unknown", got)
	}
	// the symbol of a function the graph has, and the ID for one it has not
	want := []graphdb.FoundCallee{{ID: "caller", Symbol: "caller"}, {ID: "gone", Symbol: "gone"}}
	if len(found) != 2 || found[0] != want[0] || found[1] != want[1] {
		t.Errorf("Found = %v, want %v", found, want)
	}
}
