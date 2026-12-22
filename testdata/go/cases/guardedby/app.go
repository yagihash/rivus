// Package guardedby has handlers that send a value of the request to a query. A name that ends in G has a check of the
// value that returns before the query (guarded_by); the others have none, or one that does not keep the query away.
package guardedby

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
)

var db *sql.DB

var ident = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

func invalid(names ...string) bool {
	for _, n := range names {
		if !ident.MatchString(n) {
			return true
		}
	}
	return false
}

func query(table string) {
	rows, err := db.Query(fmt.Sprintf(`SELECT * FROM "%s"`, table))
	if err == nil {
		rows.Close()
	}
}

func helperG(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if invalid(table) {
		http.Error(w, "bad table", 400)
		return
	}
	rows, err := db.Query(fmt.Sprintf(`SELECT * FROM "%s"`, table))
	if err == nil {
		rows.Close()
	}
}

func inlineG(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if !ident.MatchString(table) {
		return
	}
	db.Exec("DELETE FROM " + table)
}

func calleeSinkG(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if strings.Contains(table, `"`) || len(table) > 10 {
		return
	}
	query(table)
}

// the check is in a callee whose result is not tested: it is not read
func checkTable(w http.ResponseWriter, table string) {
	if !ident.MatchString(table) {
		panic("bad table")
	}
}

func panicCallee(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	checkTable(w, table)
	db.Exec("DROP TABLE " + table)
}

func checkedName(w http.ResponseWriter, r *http.Request) string {
	name := r.URL.Query().Get("name")
	if !ident.MatchString(name) {
		panic("bad name")
	}
	return name
}

func panicSourceG(w http.ResponseWriter, r *http.Request) {
	db.Exec("DROP TABLE " + checkedName(w, r))
}

func insideLoopG(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	for _, c := range table {
		if c == '"' {
			return
		}
	}
	db.Exec("DROP TABLE " + table)
}

func plain(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	db.Exec("DELETE FROM " + table)
}

func after(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	db.Exec("DELETE FROM " + table)
	if !ident.MatchString(table) {
		return
	}
	log.Print("done")
}

func noReturn(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if !ident.MatchString(table) {
		log.Print("bad table")
	}
	db.Exec("DELETE FROM " + table)
}

func otherField(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	db.Exec("DELETE FROM " + r.URL.RawQuery)
}

func otherValue(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	if db == nil {
		return
	}
	db.Exec("DELETE FROM " + table)
}

func loopSink(w http.ResponseWriter, r *http.Request) {
	for _, table := range r.URL.Query()["table"] {
		db.Exec("DELETE FROM " + table)
	}
}

func maybeSkip(table string) {
	if table == "" {
		return
	}
	log.Print(table)
}

// the early return of a callee does not stop the query of its caller
func earlyInCallee(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")
	maybeSkip(table)
	db.Exec("DELETE FROM " + table)
}
