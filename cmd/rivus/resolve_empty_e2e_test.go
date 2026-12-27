package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// An analyze or sites output with nothing in it is an empty list of bookmarks, so resolve answers with no
// results and exit 0; an output of rivus that is not a list of bookmarks (resolve's own) stays an error.
func TestResolveEmptyOutputsAsBookmarks(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("empty/empty.go", "package empty\n\nfunc Nothing() int { return 1 }\n")

	for _, c := range []struct {
		name string
		args []string
	}{
		{"analyze", []string{"analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./empty"}},
		{"sites", []string{"sites", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./empty"}},
	} {
		out := w.run(c.args...)
		bm := filepath.Join(w.dir, c.name+".json")
		w.write(c.name+".json", string(out))
		got := w.run("resolve", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-bookmarks", bm, "./empty")
		var res report.ResolveResult
		if err := json.Unmarshal(got, &res); err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, got)
		}
		if len(res.Results) != 0 {
			t.Errorf("%s: want no results, got %d", c.name, len(res.Results))
		}
		t.Logf("%s -> resolve: %s", c.name, got)
	}

	// Control: resolve's own output is not a list of bookmarks.
	w.write("resolved.json", string(w.run("resolve", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-bookmarks", "analyze.json", "./empty")))
	cmd := exec.Command(binary, "resolve", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-bookmarks", "resolved.json", "./empty")
	cmd.Dir = w.dir
	if err := cmd.Run(); err == nil {
		t.Error("a rivus.resolve output is not a list of bookmarks and must be refused")
	}
}
