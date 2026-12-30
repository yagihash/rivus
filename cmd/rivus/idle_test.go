package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A line of a user's model file that changes nothing is said with its place, by a command that reads the program and by
// one that does not, and the run does not fail.
func TestIdleLinesAreSaid(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/a\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "a.go"), "package a\n\nfunc F(string) {}\n")
	m := filepath.Join(t.TempDir(), "m.yaml")
	write(t, m, "model: t\nlanguage: go\nbodies:\n  reason: why\n  read_anyway: [{function: example.com/a.F}]\nentries: []\n")
	for _, args := range [][]string{{"sites", "-C", dir, "-rules", m, "./..."}, {"models", "versions", "-rules", m}} {
		var stderr bytes.Buffer
		cmd := exec.Command(binary, args...)
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v: %v: %s", args, err, stderr.String())
		}
		s := stderr.String()
		if strings.Count(s, "change nothing") != 1 || !strings.Contains(s, "bodies.reason ("+m+":4:") || !strings.Contains(s, "bodies.read_anyway ("+m+":5:") {
			t.Errorf("%v: got:\n%s", args, s)
		}
	}
}

// Beyond the ten lines that are spelled out the rest are counted, a control character of a file's name is not written
// as it is, and nothing is written where there is no such line.
func TestNoteIdleLines(t *testing.T) {
	t.Parallel()
	var lines []model.IdleLine
	for i := range 12 {
		lines = append(lines, model.IdleLine{Line: i + 1, Key: "library", Why: fmt.Sprintf("why%02d", i)})
	}
	var out bytes.Buffer
	noteIdleLines(&out, &model.Rules{Sets: []*model.RuleSet{{Origin: "a\x1b[2J.yaml", Idle: lines}}})
	s := out.String()
	for _, want := range []string{"warning: 12 line(s) of your model or rule files", `library (a\x1b[2J.yaml:1: why00)`, "why09", "; ... 2 more"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in %q", want, s)
		}
	}
	if strings.Contains(s, "why10") || strings.Contains(s, "\x1b") || strings.Count(s, "\n") != 1 {
		t.Errorf("got %q", s)
	}
	out.Reset()
	noteIdleLines(&out, &model.Rules{Sets: []*model.RuleSet{{Origin: "a.yaml"}}})
	if out.Len() != 0 {
		t.Errorf("got %q", out.String())
	}
}
