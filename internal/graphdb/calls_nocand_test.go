package graphdb_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/sg"
)

// A call with no candidate that may reach functions (implicit_unknown: one that rivus did not follow, or one that the analysis found
// a function for) has one row: the row of the unknown callees (implicit_callee_unknown). It is not also a call with no callee
// (no_candidates in `rivus graph calls`): that says there is none, and a reader that counts calls by rows must see it once.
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
		`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,end_line,end_col,entry,init,dep,exported,has_body,lang,body_hash) VALUES (1,'caller','caller',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (10,1,NULL,5,5,0,'value','f',0,0,1)`,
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
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		if e.ToFID != "" {
			t.Errorf("row with a callee %q for a call with no edge", e.ToFID)
		}
		got = append(got, e.ImplicitUnknown)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0] {
		t.Errorf("rows (ImplicitUnknown) = %v, want [true]: implicit_callee_unknown only", got)
	}
}

// A callee that only a caller's argument gives is an edge of the kind "context", on a call whose own candidates do not have it: the row
// says so (Context), and the call has the row of the unknown callees too (there may be more).
func TestWalkCallsContextEdge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := graphdb.Write(path, &graphdb.Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,end_line,end_col,entry,init,dep,exported,has_body,lang,body_hash) VALUES (1,'caller','caller',NULL,1,1,0,0,0,0,0,0,0,1,'dart',NULL)`,
		`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,end_line,end_col,entry,init,dep,exported,has_body,lang,body_hash) VALUES (2,'target','target',NULL,2,1,0,0,0,0,0,0,0,1,'dart',NULL)`,
		`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (10,1,NULL,5,5,0,'value','f',0,0,1)`,
		`INSERT INTO edges (callsite_id,from_func,to_func,kind,ncand,layer,basis) VALUES (10,1,2,'context',1,'flow','flow')`,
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
	var ctx, unknown int
	if err := d.WalkCalls(true, func(e graphdb.CallEdge) error {
		switch {
		case e.Context && e.ToFID == "target":
			ctx++
		case e.ImplicitUnknown:
			unknown++
		default:
			t.Errorf("unexpected row %+v", e)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if ctx != 1 || unknown != 1 {
		t.Errorf("context rows %d, unknown rows %d, want 1 and 1", ctx, unknown)
	}
}
