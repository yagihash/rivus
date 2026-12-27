package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The methods of Store have no implementation, so each call of them is a call with no model. The functions are named by what
// data of the source does at them.
const stoppedMain = `package main

import "example.com/tmp/lib"

type Store interface {
	Direct(s string)
	OneDown(s string)
	TwoDown(s string)
	Field(s string)
	Unread(s string) string
	Flag(s string) bool
	Read(s string) string
	Clean(s string)
}

type rec struct{ v, other string }

func one(st Store, s string)   { st.OneDown(s) }
func two(st Store, s string)   { three(st, s) }
func three(st Store, s string) { st.TwoDown(s) }
func field(st Store, r rec)    { st.Field(r.v) }
func clean(st Store, s string) { st.Clean(s) }

func F(st Store) {
	st.Direct(lib.Source())
	st.Direct(lib.Source())
	st.Direct("constant")
	one(st, lib.Source())
	two(st, lib.Source())
	field(st, rec{v: lib.Source()})
	clean(st, "constant")
	st.Unread(lib.Source())
	if st.Flag(lib.Source()) {
		return
	}
	lib.Sink(st.Read(lib.Source()))
}
`

type stoppedRow struct {
	symbol         string
	calls, stopped int
}

func stoppedRows(syms []report.SymbolCoverage) []stoppedRow {
	var out []stoppedRow
	for _, s := range syms {
		out = append(out, stoppedRow{s.Symbol, s.Calls, s.StoppedCalls})
	}
	return out
}

// "models coverage" tells the calls with no model where data of a source stops from the ones that carry it on or get none.
func TestModelsCoverageListsTheCallsThatStopAFlow(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", stoppedMain)
	out := w.run("models", "coverage", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./main")
	var cov report.Coverage
	if err := json.Unmarshal(out, &cov); err != nil {
		t.Fatal(err)
	}
	const store = "(example.com/tmp/main.Store)."
	want := []stoppedRow{
		{store + "Direct", 3, 2},
		{store + "Field", 1, 1},
		{store + "Flag", 1, 1},
		{store + "OneDown", 1, 1},
		{store + "TwoDown", 1, 1},
		{store + "Unread", 1, 1},
	}
	if !cov.StoppedMeasured || !reflect.DeepEqual(stoppedRows(cov.Stopped), want) {
		t.Errorf("measured=%v stopped=%+v, want %+v", cov.StoppedMeasured, stoppedRows(cov.Stopped), want)
	}
	wantPkg := []report.PackageCoverage{{Package: "example.com/tmp/main", Symbols: 8, Calls: 10, StoppedCalls: 7, Findings: 1}}
	if !reflect.DeepEqual(cov.Packages, wantPkg) {
		t.Errorf("packages = %+v, want %+v", cov.Packages, wantPkg)
	}
	if again := w.run("models", "coverage", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./main"); !bytes.Equal(out, again) {
		t.Errorf("a second run differs:\n%s\n%s", out, again)
	}
	var top report.Coverage
	if err := json.Unmarshal(w.run("models", "coverage", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-top", "1", "./main"), &top); err != nil {
		t.Fatal(err)
	}
	if len(top.Symbols) != 1 || len(top.Packages) != 1 || len(top.Stopped) != 1 {
		t.Errorf("-top 1: %d symbols, %d packages, %d stopped", len(top.Symbols), len(top.Packages), len(top.Stopped))
	}
}

// A saved index does not say which calls stop a flow, and the output says that it was not measured.
func TestModelsCoverageFromAnIndexDoesNotMeasureStops(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("main/main.go", stoppedMain)
	db := w.out("index.db")
	w.run("index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", db, "./main")
	var cov report.Coverage
	if err := json.Unmarshal(w.run("models", "coverage", "-db", db), &cov); err != nil {
		t.Fatal(err)
	}
	if cov.StoppedMeasured || len(cov.Stopped) != 0 || len(cov.Packages) != 1 {
		t.Errorf("coverage from the index = %+v", cov)
	}
}

// The same in Dart: a call whose result is read carries the data on, and one that gets a constant has none to stop.
func TestModelsCoverageListsTheDartCallsThatStopAFlow(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "unmodeled_stops")
	var cov report.Coverage
	rivusJSON(t, &cov, "models", "coverage", "-rules", filepath.Join(fx.dir, "rules.yaml"), "-rules", filepath.Join(fx.dir, "rules.rules.yaml"), "-ir", fx.ir)
	const store = "package:unmodeled_stops/lib.dart#Store."
	want := []stoppedRow{
		{store + "direct", 3, 2},
		{store + "flag", 1, 1},
		{store + "oneDown", 1, 1},
	}
	if !cov.StoppedMeasured || !reflect.DeepEqual(stoppedRows(cov.Stopped), want) {
		t.Errorf("measured=%v stopped=%+v, want %+v", cov.StoppedMeasured, stoppedRows(cov.Stopped), want)
	}
	wantPkg := []report.PackageCoverage{{Package: "package:unmodeled_stops", Symbols: 5, Calls: 7, StoppedCalls: 4, Findings: 1}}
	if !reflect.DeepEqual(cov.Packages, wantPkg) {
		t.Errorf("packages = %+v, want %+v", cov.Packages, wantPkg)
	}
}
