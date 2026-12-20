package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// query -db refuses what it cannot answer from: a file without the flow layer, flags that steer an analysis, and two saved results at once.
func TestQueryDBRefuses(t *testing.T) {
	t.Parallel()
	app, _ := graphProject(t)
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, app, nil, "index", "-db", db, "./...")

	if out := runFail(t, app, "query", "-db", db, "-sink", "x.Y"); !strings.Contains(out, "holds no findings") {
		t.Errorf("a file without findings: %s", out)
	}
	if out := runFail(t, app, "query", "-db", db, "-index", db, "-sink", "x.Y"); !strings.Contains(out, "cannot be combined") {
		t.Errorf("two saved results: %s", out)
	}
	if out := runFail(t, app, "query", "-db", db, "-sink", "x.Y", "-k", "3"); !strings.Contains(out, "query -db answers from the saved db and analyses nothing: -k") {
		t.Errorf("a flag that steers an analysis: %s", out)
	}
	if out := runFail(t, app, "query", "-db", filepath.Join(t.TempDir(), "none.db"), "-sink", "x.Y"); out == "" {
		t.Error("a file that is not there is refused without a word")
	}
}
