package graphq_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/graphq"
	"github.com/yagihash/rivus/internal/sg"
)

// The hint "N calls of the project ... were not followed" counts the calls written in the project only: a call through an interface
// or a function value inside a dependency (dep = 1) is not one that a question about the project is about.
func TestCallersHintCountsNotFollowedCallsOfTheProjectOnly(t *testing.T) {
	for _, c := range []struct {
		name string
		rows []string
		want string // the count in the hint; "" when there is no hint
	}{
		{"only a dependency", []string{
			`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (10,2,NULL,5,5,0,'value','f',0,0,1)`,
			`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (11,2,NULL,6,5,0,'interface','m',0,0,1)`,
		}, ""},
		{"a dependency and the project", []string{
			`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (10,2,NULL,5,5,0,'value','f',0,0,1)`,
			`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (11,2,NULL,6,5,0,'interface','m',0,0,1)`,
			`INSERT INTO callsites (id,func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES (12,1,NULL,7,5,0,'value','g',0,0,1)`,
		}, "1 calls of the project"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "g.db")
			if _, err := graphdb.Write(path, &graphdb.Input{Graph: &sg.Program{}}); err != nil {
				t.Fatal(err)
			}
			raw, err := sql.Open("sqlite", "file:"+path)
			if err != nil {
				t.Fatal(err)
			}
			rows := append([]string{
				`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,end_line,end_col,entry,init,dep,exported,has_body,lang,body_hash) VALUES (1,'T','T',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
				`INSERT INTO funcs (id,fid,symbol,file_id,line,col,offset,end_line,end_col,entry,init,dep,exported,has_body,lang,body_hash) VALUES (2,'D','D',NULL,2,1,1,0,0,0,0,1,0,1,'go',NULL)`,
			}, c.rows...)
			for _, q := range rows {
				if _, err := raw.Exec(q); err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
			raw.Close()
			db, err := graphdb.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			r, err := graphq.New(db).Callers("T", graphq.Options{})
			if err != nil {
				t.Fatal(err)
			}
			var hint string
			for _, h := range r.Hints {
				if strings.Contains(h, "were not followed") {
					hint = h
				}
			}
			switch {
			case c.want == "" && hint != "":
				t.Errorf("the calls inside a dependency are counted: %q", hint)
			case c.want != "" && !strings.HasPrefix(hint, c.want):
				t.Errorf("hint = %q, want it to begin with %q", hint, c.want)
			}
		})
	}
}
