package main

import (
	"errors"
	"os"
	"os/exec"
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

// A file of the structure layer only is refused with the guide and its own exit code; a file with the flow layer and no finding
// answers with 0 findings.
func TestQueryDBNoFlowLayer(t *testing.T) {
	t.Parallel()
	app, _ := graphProject(t)
	dir := t.TempDir()
	structure := filepath.Join(dir, "s.db")
	runIn(t, binary, app, nil, "index", "-db", structure, "./...")
	flow := filepath.Join(dir, "f.db")
	runIn(t, binary, app, nil, "index", "-flow", "-db", flow, "./...")
	bms := filepath.Join(dir, "b.json")
	if err := os.WriteFile(bms, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"query", "-db", structure, "-sink", "x.Y"},
		{"resolve", "-db", structure, "-bookmarks", bms},
	} {
		cmd := exec.Command(binary, args...)
		cmd.Stdin = noInput()
		cmd.Dir = app
		out, err := cmd.CombinedOutput()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != exitNoFlowLayer {
			t.Fatalf("%v: want exit %d, got %v\n%s", args, exitNoFlowLayer, err, out)
		}
		if !strings.Contains(string(out), "この DB には流れの層がありません") || !strings.Contains(string(out), "rivus index -flow -db "+structure) {
			t.Errorf("%v: no guide: %s", args, out)
		}
	}

	if out := runIn(t, binary, app, nil, "query", "-db", flow, "-sink", "x.Y"); strings.Contains(string(out), "流れの層がありません") {
		t.Errorf("a file with the flow layer was refused: %s", out)
	}
}
