package main

import (
	"encoding/json"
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

	out := runIn(t, binary, app, nil, "query", "-db", flow, "-sink", "x.Y")
	if strings.Contains(string(out), "流れの層がありません") {
		t.Errorf("a file with the flow layer was refused: %s", out)
	}
	var res struct {
		Matched  []json.RawMessage `json:"matched"`
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("the answer is not JSON: %v\n%s", err, out)
	}
	if len(res.Findings) != 0 {
		t.Errorf("a file with the flow layer and no finding answered with findings: %s", out)
	}
}

// A file made from other source is refused by query and resolve (exit 6, the differences named); with -stale they answer, marked
// "stale": true with the differences. The findings are the file's, the same as when it was fresh.
func TestQueryResolveDBStale(t *testing.T) {
	t.Parallel()
	app, _ := graphProject(t)
	dir := t.TempDir()
	db := filepath.Join(dir, "f.db")
	runIn(t, binary, app, nil, "index", "-flow", "-db", db, "./...")
	bms := filepath.Join(dir, "b.json")
	if err := os.WriteFile(bms, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	queryArgs := []string{"query", "-db", db, "-sink", "x.Y"}
	resolveArgs := []string{"resolve", "-db", db, "-bookmarks", bms}

	// fresh: no mark
	for _, args := range [][]string{queryArgs, resolveArgs} {
		if out := runIn(t, binary, app, nil, args...); strings.Contains(string(out), `"stale"`) {
			t.Errorf("%v: a fresh file is marked: %s", args, out)
		}
	}
	edit(t, filepath.Join(app, "main.go"), func(s string) string { return s + "\nfunc extra() {}\n" })()
	for _, args := range [][]string{queryArgs, resolveArgs} {
		cmd := exec.Command(binary, args...)
		cmd.Stdin = noInput()
		cmd.Dir = app
		out, err := cmd.CombinedOutput()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != exitStale || !strings.Contains(string(out), "file changed: main.go") {
			t.Fatalf("%v: want exit %d with the differences, got %v\n%s", args, exitStale, err, out)
		}
		if strings.Contains(string(out), `"schema_version"`) {
			t.Errorf("%v: an old file answered: %s", args, out)
		}
		var got struct {
			Stale        bool     `json:"stale"`
			StaleReasons []string `json:"stale_reasons"`
		}
		withStale := append([]string{args[0], "-stale"}, args[1:]...)
		if err := json.Unmarshal(runIn(t, binary, app, nil, withStale...), &got); err != nil {
			t.Fatal(err)
		}
		if !got.Stale || len(got.StaleReasons) == 0 || !strings.Contains(strings.Join(got.StaleReasons, "\n"), "file changed: main.go") {
			t.Errorf("%v: -stale: %+v", withStale, got)
		}
	}
}
