package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The function values given to a function of the core libraries that has no model row (testdata/dart/cases/norowcallbacks): the
// analysis takes them to be called, so the call graph has an implicit edge to each, or says that there may be more when the
// function is not known. A function with a row is as its row says: identical moves nothing, so it has no edge.
func TestDartGraphCallsNoRowCallbacks(t *testing.T) {
	t.Parallel()
	// the paths of the findings go through the callbacks, and each of their hops is an edge
	driftWant(t, driftDart(t, "norowcallbacks"), nil)

	dir := driftAbs(t, "testdata", "dart", "cases", "norowcallbacks")
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, dir, driftDartEnv(t, os.Getenv("RIVUS_DART")), "index", "-lang", "dart", "-db", db, "./...")
	out := runIn(t, binary, dir, nil, "graph", "calls", "-db", db)

	name := func(id string) string { return id[strings.LastIndex(id, "#")+1:] }
	callees := map[string][]string{}
	var unknown []string
	for _, ln := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var l implicitLine
		if err := json.Unmarshal([]byte(ln), &l); err != nil {
			t.Fatalf("%v: %s", err, ln)
		}
		switch {
		case l.Implicit && l.Callee != nil:
			callees[name(l.Caller)] = append(callees[name(l.Caller)], name(l.Callee.ID))
		case l.Unresolved == "implicit_callee_unknown":
			unknown = append(unknown, name(l.Caller))
		}
	}
	want := map[string][]string{
		"closure":  {"closure$1"},
		"tearOff":  {"run"},
		"variable": {"variable$1"},
		"withRow":  {"withRow$1"},
	}
	if !reflect.DeepEqual(callees, want) {
		t.Errorf("implicit edges: %v, want %v", callees, want)
	}
	if !slices.Equal(unknown, []string{"parameter"}) {
		t.Errorf("calls that may run more: %v, want [parameter]", unknown)
	}
}
