package main

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// A rule file of the old format is refused wherever a command reads rules, with its line and where to read how to move
// it. A file that the project brings is refused in the same words, which quote nothing of it.
func TestOldFormatRuleFileIsRefused(t *testing.T) {
	t.Parallel()
	const old = "# rules\nsinks:\n  - {symbol: example.com/tmp/lib.Sink, category: secretcategory, args: [0]}\n"
	w := newWorkspace(t)
	w.write("old.yaml", old)
	bookmarks, _ := w.bookmarks()

	project := newWorkspace(t)
	project.write(".rivus/rules/old.yaml", old)

	for _, tc := range []struct {
		name string
		ws   *workspace
		args []string
	}{
		{"sites", w, []string{"sites", "-rules", "old.yaml", "./main"}},
		{"analyze", w, []string{"analyze", "-rules", "old.yaml", "./main"}},
		{"analyze beside a model file", w, []string{"analyze", "-rules", "rules.yaml", "-rules", "old.yaml", "./main"}},
		{"query -sink", w, []string{"query", "-rules", "old.yaml", "-sink", "example.com/tmp/lib.Sink", "./main"}},
		{"query -source", w, []string{"query", "-rules", "old.yaml", "-source", "example.com/tmp/lib.Source", "./main"}},
		{"query -site", w, []string{"query", "-rules", "old.yaml", "-site", "main/main.go:6", "./main"}},
		{"index", w, []string{"index", "-rules", "old.yaml", "-db", w.out("g.db"), "./main"}},
		{"resolve", w, []string{"resolve", "-rules", "old.yaml", "-bookmarks", bookmarks, "./main"}},
		{"models coverage", w, []string{"models", "coverage", "-rules", "old.yaml", "./main"}},
		{"models heavy", w, []string{"models", "heavy", "-rules", "old.yaml", "./main"}},
		{"models versions", w, []string{"models", "versions", "-rules", "old.yaml"}},
		{"project rules, analyze", project, []string{"analyze", "./main"}},
		{"project rules, sites", project, []string{"sites", "./main"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binary, tc.args...)
			cmd.Stdin, cmd.Dir = noInput(), tc.ws.dir
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("%v, want exit code 1: %s", err, out)
			}
			for _, want := range []string{"old.yaml:2: E-old-format: ", "no longer read", "rivus-usage skill"} {
				if !strings.Contains(string(out), want) {
					t.Errorf("no %q in: %s", want, out)
				}
			}
			if strings.Contains(string(out), "secretcategory") {
				t.Errorf("the file is quoted: %s", out)
			}
		})
	}
}
