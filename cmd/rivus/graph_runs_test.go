package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The edge of a call whose code is not read (the callee of valuecalls that cannot be seen) is on the call that runs the closure's body,
// not on the place that made or passed it: a range-over-func body is run by the call of its iterator, a closure given to a standard
// library function that the table names is run by that call, and a closure given to a function that nothing names is not an edge at
// all: the call is marked implicit_callee_unknown. Nothing is an edge of kind call to the closure from where it is made.
func TestGraphRunsEdgeOnRunningCall(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := `package ex

import (
	"iter"
	"net/http"
	"slices"
	"sort"
)

func Std(xs []int) {
	for v := range slices.Values(xs) {
		_ = v
	}
}

func Sort(xs []int) {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
}

func Param(it iter.Seq[int]) {
	for v := range it {
		_ = v
	}
}

func Handle(mux *http.ServeMux) {
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {})
}
`
	for name, body := range map[string]string{"go.mod": "module ex\n\ngo 1.24\n", "a.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-db", db, "-C", dir, "./...")
	type row struct {
		Site, Caller, Kind, Unresolved string
		Implicit                       bool
		Callee                         struct{ ID string }
	}
	var rows []row
	for _, l := range strings.Split(string(runIn(t, binary, dir, nil, "graph", "calls", "-db", db)), "\n") {
		if l == "" {
			continue
		}
		var r row
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatalf("%v: %s", err, l)
		}
		rows = append(rows, r)
	}
	find := func(caller string, f func(row) bool) *row {
		for i := range rows {
			if rows[i].Caller == caller && f(rows[i]) {
				return &rows[i]
			}
		}
		return nil
	}
	// The implicit row of a range-over-func body has no `site` (the sort.Slice row below has one), so Site is not checked here.
	if r := find("ex.Std", func(r row) bool { return r.Callee.ID == "ex.Std$1" }); r == nil || !r.Implicit {
		t.Errorf("the range-over-func body ex.Std$1 is not an implicit edge of the call of its iterator: %+v", r)
	}
	if r := find("ex.Sort", func(r row) bool { return r.Callee.ID == "ex.Sort$1" }); r == nil || !r.Implicit || r.Site == "" {
		t.Errorf("the closure given to sort.Slice is not an implicit edge of the call of sort.Slice: %+v", r)
	}
	for _, c := range []struct{ caller, what string }{{"ex.Param", "an iterator that is a parameter"}, {"ex.Handle", "a closure given to a function that nothing names"}} {
		if find(c.caller, func(r row) bool { return r.Unresolved == "implicit_callee_unknown" }) == nil {
			t.Errorf("%s: %s is not marked implicit_callee_unknown", c.caller, c.what)
		}
	}
	if r := find("ex.Handle", func(r row) bool { return strings.HasPrefix(r.Callee.ID, "ex.Handle$") }); r != nil {
		t.Errorf("an edge to the closure that ex.Handle made, with no row that says it is run: %+v", r)
	}
	for _, r := range rows {
		if strings.Contains(r.Callee.ID, "$") && r.Kind != "value" && !r.Implicit && strings.HasPrefix(r.Callee.ID, r.Caller+"$") {
			t.Errorf("the make site of %s is a call from %s: %+v", r.Callee.ID, r.Caller, r)
		}
	}
}
