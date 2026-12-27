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

// A label of used_as that no loaded rule takes makes no sink: it is said, once, with its place. The labels are one of the
// user's own and a bundled one; the rule that takes them is there, is not there, or is left out by a flag
// (-no-project-rules leaves out a rule file of the project, which is the only flag that takes a rule away). A bundled
// label is taken by the shipped rule file, which no flag takes away.
func TestUnreceivedLabelsAreSaid(t *testing.T) {
	t.Parallel()
	const (
		head    = "model: t\nlanguage: go\nlabels:\n  used_as:\n    - {name: my/sink.run, means: a sink of mine}\nentries:\n"
		rules   = "rules:\n  - rule: mine\n    pairs:\n      - {pair: input, value_from: [{label: '*'}], used_as: [{label: my/sink.run}]}\n"
		warning = "no loaded rule takes"
	)
	rows := map[string]func(label string) string{
		"function": func(label string) string {
			return "  - function: example.com/a.F\n    used_as: [{label: " + label + ", at: arg0}]\n"
		},
		"extend": func(label string) string {
			return "  - extend: path/filepath.Clean\n    add:\n      used_as: [{label: " + label + ", at: arg0}]\n"
		},
	}
	for _, c := range []struct {
		name, label   string
		rule, project bool
		args          []string
		said          bool
	}{
		{name: "own, a rule", label: "my/sink.run", rule: true},
		{name: "own, no rule", label: "my/sink.run", said: true},
		{name: "own, a rule of the project", label: "my/sink.run", rule: true, project: true},
		{name: "own, the rule left out by a flag", label: "my/sink.run", rule: true, project: true, args: []string{"-no-project-rules"}, said: true},
		{name: "bundled, a rule", label: "sql.statement"},
		{name: "bundled, no rule of the user's", label: "sql.statement", args: []string{"-no-builtin-rules"}},
		{name: "bundled, built-in sources and sinks left out", label: "sql.statement", args: []string{"-no-builtin-sources-sinks"}},
		{name: "bundled, no bundled rule takes it", label: "store.write, store: {name: n, key: {fixed: k}}", said: true},
	} {
		for kind, row := range rows {
			t.Run(c.name+"/"+kind, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				write(t, filepath.Join(dir, "go.mod"), "module example.com/a\n\ngo 1.27\n")
				write(t, filepath.Join(dir, "a.go"), "package a\n\nfunc F(string) {}\n")
				m := filepath.Join(t.TempDir(), "m.yaml")
				write(t, m, head+row(c.label))
				args := append([]string{"sites", "-C", dir, "-rules", m}, c.args...)
				switch {
				case c.project:
					write(t, filepath.Join(dir, ".rivus", "rules", "r.yaml"), rules)
				case c.rule:
					r := filepath.Join(t.TempDir(), "r.yaml")
					write(t, r, rules)
					args = append(args, "-rules", r)
				}
				var stderr bytes.Buffer
				cmd := exec.Command(binary, append(args, "./...")...)
				cmd.Stderr = &stderr
				if err := cmd.Run(); err != nil {
					t.Fatalf("%v: %s", err, stderr.String())
				}
				got := strings.Count(stderr.String(), warning)
				label, _, _ := strings.Cut(c.label, ",")
				want := fmt.Sprintf("%s (%s:7)", label, m) // the line of the entry
				if c.said && (got != 1 || !strings.Contains(stderr.String(), want)) {
					t.Errorf("want one warning with %q, got:\n%s", want, stderr.String())
				}
				if !c.said && got != 0 {
					t.Errorf("want no warning, got:\n%s", stderr.String())
				}
			})
		}
	}
}

// A label is said once, over files and lines; beyond the ten that are spelled out, the rest are counted; a control
// character of a file's name is not written as it is.
func TestNoteUnreceivedLabels(t *testing.T) {
	t.Parallel()
	var uses []model.UnreceivedLabel
	for i := range 12 {
		uses = append(uses, model.UnreceivedLabel{Label: fmt.Sprintf("my/sink.n%02d", i), Line: i + 1})
	}
	rules := &model.Rules{Sets: []*model.RuleSet{
		{Origin: "a\x1b[2J.yaml", Unreceived: uses},
		{Origin: "b.yaml", Unreceived: uses[:1]},
	}}
	var out bytes.Buffer
	noteUnreceivedLabels(&out, rules)
	s := out.String()
	for _, want := range []string{"takes 12 label(s)", `my/sink.n00 (a\x1b[2J.yaml:1)`, "my/sink.n09", "; ... 2 more"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in %q", want, s)
		}
	}
	if strings.Contains(s, "my/sink.n10") || strings.Contains(s, "b.yaml") || strings.Contains(s, "\x1b") || strings.Count(s, "\n") != 1 {
		t.Errorf("got %q", s)
	}
	out.Reset()
	noteUnreceivedLabels(&out, &model.Rules{Sets: []*model.RuleSet{{Origin: "a.yaml"}}})
	if out.Len() != 0 {
		t.Errorf("got %q", out.String())
	}
}

// A command that reads no program says it too.
func TestUnreceivedLabelsOfACommandThatReadsNoCode(t *testing.T) {
	t.Parallel()
	m := filepath.Join(t.TempDir(), "m.yaml")
	write(t, m, "model: t\nlanguage: go\nlabels:\n  used_as:\n    - {name: my/sink.run, means: a sink of mine}\nentries:\n  - function: example.com/a.F\n    used_as: [{label: my/sink.run, at: arg0}]\n")
	var stderr bytes.Buffer
	cmd := exec.Command(binary, "models", "versions", "-rules", m)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	if want := "my/sink.run (" + m + ":7)"; !strings.Contains(stderr.String(), want) {
		t.Errorf("no %q in:\n%s", want, stderr.String())
	}
}
