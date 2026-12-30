package graphdb

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// callsFixture writes a graph file whose call sites meet and miss each condition of the queries of interface methods and of
// calls that are not followed. The rows of the functions 1 and 2 are not in the order of their ids.
func callsFixture(t *testing.T) (path string, raw *sql.DB) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: &sg.Program{}}); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { raw.Close() })
	for _, q := range []string{
		`INSERT INTO funcs VALUES (1,'a','a',NULL,1,1,0,0,0,0,0,0,0,1,'go',NULL)`,
		`INSERT INTO funcs VALUES (2,'b','b',NULL,1,1,0,0,0,0,0,0,0,1,'dart',NULL)`,
		`INSERT INTO funcs VALUES (3,'dep','dep',NULL,1,1,0,0,0,0,0,1,0,1,'go',NULL)`,
		// id, func, file, line, col, offset, kind, callee, ncand, is_go, implicit_unknown
		`INSERT INTO callsites VALUES (10,2,NULL,9,1,0,'builtin','dart:core#dynamic.invoke',0,0,0)`,
		`INSERT INTO callsites VALUES (11,2,NULL,3,1,0,'value',NULL,0,0,1)`,
		`INSERT INTO callsites VALUES (12,1,NULL,7,2,0,'interface','(I).M',0,0,1)`,
		`INSERT INTO callsites VALUES (13,1,NULL,7,1,0,'builtin','x#dynamic.invoke',0,0,0)`,
		`INSERT INTO callsites VALUES (14,1,NULL,1,1,0,'interface','(I).M',1,0,0)`,
		`INSERT INTO callsites VALUES (15,1,NULL,2,1,0,'interface','(J).N',0,0,0)`,
		`INSERT INTO callsites VALUES (16,1,NULL,4,1,0,'builtin','len',0,0,0)`,
		`INSERT INTO callsites VALUES (17,1,NULL,5,1,0,'static','(I).M',0,0,1)`,
		`INSERT INTO callsites VALUES (18,3,NULL,5,1,0,'interface','(I).M',0,0,1)`,
		`INSERT INTO callsites VALUES (19,1,NULL,6,1,0,'interface',NULL,2,0,0)`,
		`INSERT INTO edges VALUES (14,1,2,'interface',1,'structure','type',NULL)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	return path, raw
}

type callAnswers struct {
	method      MethodRow
	methods     []MethodRow
	edges       []Edge
	notFollowed int
	total       int
	unresolved  []int64
}

func readCallAnswers(t *testing.T, path string) callAnswers {
	t.Helper()
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var a callAnswers
	if a.method, err = d.InterfaceMethod("(I).M"); err != nil {
		t.Fatal(err)
	}
	if a.methods, err = d.InterfaceMethods(); err != nil {
		t.Fatal(err)
	}
	if a.edges, err = d.InterfaceEdges("(I).M"); err != nil {
		t.Fatal(err)
	}
	if a.notFollowed, err = d.NotFollowedCalls(); err != nil {
		t.Fatal(err)
	}
	total, rows, err := d.UnresolvedCallsIn([]int64{2, 1}, 5)
	if err != nil {
		t.Fatal(err)
	}
	a.total = total
	for _, r := range rows {
		a.unresolved = append(a.unresolved, r.ID)
	}
	return a
}

// A file made before the indexes (SchemaVersion is the same) gives the same answers.
func TestCallQueriesAnswerTheSameWithoutTheIndexes(t *testing.T) {
	path, raw := callsFixture(t)
	want := callAnswers{
		method:      MethodRow{Callee: "(I).M", Sites: 3, Zero: 2, Go: 3},
		methods:     []MethodRow{{"(I).M", 3, 2, 3}, {"(J).N", 1, 1, 1}},
		edges:       []Edge{{CallSite: 14, From: 1, To: 2, Kind: "interface", NCand: 1}},
		notFollowed: 2,
		// by function, then line, then column; the two conditions interleave
		total:      5,
		unresolved: []int64{15, 13, 12, 11, 10},
	}
	if got := readCallAnswers(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("with the indexes:\n got %+v\nwant %+v", got, want)
	}
	for _, q := range []string{`DROP INDEX callsites_iface`, `DROP INDEX callsites_nocand`} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if got := readCallAnswers(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("without the indexes:\n got %+v\nwant %+v", got, want)
	}
}

func TestCallQueriesUseTheirIndexes(t *testing.T) {
	_, raw := callsFixture(t)
	for _, c := range []struct {
		name, query, index string
		args               []any
	}{
		{"InterfaceMethod", interfaceMethodQuery, "callsites_iface", []any{"(I).M"}},
		{"InterfaceMethods", interfaceMethodsQuery, "callsites_iface", nil},
		{"InterfaceEdges", interfaceEdgesQuery, "callsites_iface", []any{"(I).M"}},
		{"NotFollowedCalls", notFollowedCallsQuery, "callsites_nocand", nil},
		{"UnresolvedCallsIn", unresolvedCallsQuery("?,?"), "callsites_nocand", []any{1, 2, 1, 2}},
	} {
		rows, err := raw.Query(`EXPLAIN QUERY PLAN `+c.query, c.args...)
		if err != nil {
			t.Fatal(err)
		}
		var plan []string
		for rows.Next() {
			var id, parent, unused int
			var detail string
			if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
				t.Fatal(err)
			}
			plan = append(plan, detail)
		}
		rows.Close()
		got := fmt.Sprint(plan)
		if !strings.Contains(got, c.index) {
			t.Errorf("%s does not use %s: %s", c.name, c.index, got)
		}
		t.Logf("%s: %s", c.name, got)
	}
}
