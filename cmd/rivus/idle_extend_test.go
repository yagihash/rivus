package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// An `extend` that did nothing is said with its line and why, one that took effect is not, under each flag that leaves
// out something bundled. The program uses no gin, so what is added to it is applied nowhere.
func TestIdleExtendsAreSaid(t *testing.T) {
	t.Parallel()
	const (
		models = "model: t\nlanguage: go\nentries:\n" + // lines 1 to 3
			"- extend: (*database/sql.DB).Query\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n" + // 4: a sink that is there
			"- extend: (*database/sql.Tx).Query\n  add: {used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]}\n" + // 6: in part new
			"- extend: path/filepath.Clean\n  add: {moves: [{from: arg0, to: result}]}\n" + // 8: a move that is there
			"- extend: (*github.com/gin-gonic/gin.Context).Param\n  add: {value_from: none}\n" + // 10: unused library
			"- extend: (*github.com/gin-gonic/gin.Context).Query\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n" + // 12: unused library
			"- extend: path/filepath.Base\n  add: {adds_check: [{label: html.escaped, at: result}]}\n" + // 14: stands on a bundled move
			"- extend: (*database/sql.DB).Exec\n  add: {used_as: [{label: file.path, at: arg1}]}\n" // 16: new
		rules = "rules:\n" + // line 1
			"- extend: sql_injection\n  add: {to_pair: {input: {used_as: [{label: sql.statement}]}}}\n" + // 2
			"- extend: sql_injection\n  add: {to_pair: {file_content: {used_as: [{function: (*database/sql.DB).Query, at: arg0}]}}}\n" + // 4
			"- extend: sql_injection\n  add: {to_pair: {file_content: {value_from: [{label: file.content}], used_as: [{function: example.com/a.Sink, at: arg0}]}}}\n" + // 6: in part new
			"- extend: sql_injection\n  add: {to_pair: {input: {used_as: [{function: (*github.com/gin-gonic/gin.Context).Query, at: arg0}]}}}\n" + // 8: unused library, a rule
			"- extend: sql_injection\n  add: {to_pair: {input: {used_as: [{function: example.com/a.Sink, at: arg0}]}}}\n" + // 10: new
			"- extend: sql_injection\n  add: {not_reported_when_checked: [converted.number]}\n" // 12: a check that is there
	)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/a\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "a.go"), "package a\n\nfunc Sink(string) {}\n")
	m, r := filepath.Join(t.TempDir(), "m.yaml"), filepath.Join(t.TempDir(), "r.yaml")
	write(t, m, models)
	write(t, r, rules)
	said := regexp.MustCompile(`\(([^()]*/[mr]\.yaml):(\d+): `)
	for _, c := range []struct {
		name string
		args []string
		// the lines that each warning names, "file line"
		idle, unused []string
	}{
		{name: "no flag", idle: []string{"m 4", "m 6", "m 8", "r 2", "r 4", "r 6", "r 12"}, unused: []string{"m 10", "m 12"}},
		// the bundled sources and sinks are out, so an `extend` that says one again is what gives it
		{name: "no sources and sinks", args: []string{"-no-builtin-sources-sinks"}, idle: []string{"m 8", "r 12"}, unused: []string{"m 10", "m 12"}},
		// the bundled rows are out: what is added to them applies alone, but a check without its move
		{name: "no rules", args: []string{"-no-builtin-rules"}, idle: []string{"m 14", "r 2", "r 6", "r 12"}},
	} {
		for _, command := range []string{"sites", "analyze"} {
			t.Run(c.name+"/"+command, func(t *testing.T) {
				t.Parallel()
				args := append([]string{command, "-C", dir, "-rules", m, "-rules", r}, c.args...)
				var stderr bytes.Buffer
				cmd := exec.Command(binary, append(args, "./...")...)
				cmd.Stderr = &stderr
				if err := cmd.Run(); err != nil {
					t.Fatalf("%v: %s", err, stderr.String())
				}
				var idle, unused []string
				for _, line := range bytes.Split(stderr.Bytes(), []byte("\n")) {
					to := &idle
					switch {
					case bytes.Contains(line, []byte("change nothing")):
					case bytes.Contains(line, []byte("are not applied")):
						to = &unused
					default:
						continue
					}
					for _, x := range said.FindAllSubmatch(line, -1) {
						*to = append(*to, filepath.Base(string(x[1]))[:1]+" "+string(x[2]))
					}
				}
				want := c.unused
				// analyze lists what these add as unmatched, and does not say it twice
				if command == "analyze" {
					want = nil
				}
				if got := strings.Count(stderr.String(), "gin.Context).Param"); len(c.unused) > 0 && got != 1 {
					t.Errorf("the unapplied `extend` of Param is said %d times, want once:\n%s", got, stderr.String())
				}
				if !slices.Equal(idle, c.idle) || !slices.Equal(unused, want) {
					t.Errorf("change nothing: %v, want %v; not applied: %v, want %v\n%s", idle, c.idle, unused, want, stderr.String())
				}
			})
		}
	}
}

// An `extend` that is not applied is left to unmatched_rules only where that names its function in the same file.
func TestUnloadedExtendsListedAsUnmatched(t *testing.T) {
	t.Parallel()
	line := func(n int, name string) model.IdleLine {
		return model.IdleLine{Line: n, Key: "extend " + name, Why: "why", PackNotLoadedFor: name}
	}
	rules := &model.Rules{Sets: []*model.RuleSet{{Origin: "a.yaml", Idle: []model.IdleLine{line(1, "a.F"), line(2, "a.G"), line(3, "a.T.f")}}}}
	var out bytes.Buffer
	noteUnloadedExtends(&out, rules, []report.UnmatchedRule{{Symbol: "a.F", File: "a.yaml"}, {Symbol: "a.G", File: "b.yaml"}, {Type: "a.T.f", File: "a.yaml"}})
	if want := "rivus: warning: 1 extend(s) of your model or rule files are not applied: extend a.G (a.yaml:2: why)\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// A pack that is refused for the version of its library is not loaded although the program uses it: the reason of its
// `extend` does not say that the library is unused.
func TestIdleExtendOfARefusedPack(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const version = "v0.10.0"
	write(t, filepath.Join(dir, "go.mod"), "module example.com/a\n\ngo 1.27\n\nrequire github.com/getsentry/sentry-go "+version+"\n")
	write(t, filepath.Join(dir, "a.go"), "package a\n\nimport \"github.com/getsentry/sentry-go\"\n\nfunc F() { sentry.CaptureMessage(\"x\") }\n")
	write(t, filepath.Join(dir, "vendor", "modules.txt"), "# github.com/getsentry/sentry-go "+version+"\n## explicit; go 1.21\ngithub.com/getsentry/sentry-go\n")
	write(t, filepath.Join(dir, "vendor", "github.com", "getsentry", "sentry-go", "s.go"), "package sentry\n\nfunc CaptureMessage(string) {}\n")
	m := filepath.Join(t.TempDir(), "m.yaml")
	write(t, m, "model: t\nlanguage: go\nentries:\n- extend: github.com/getsentry/sentry-go.CaptureMessage\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n")
	for _, command := range []string{"sites", "analyze"} {
		var stderr bytes.Buffer
		cmd := exec.Command(binary, command, "-C", dir, "-rules", m, "./...")
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s: %v: %s", command, err, stderr.String())
		}
		for _, want := range []string{"(version_outside_verified)", "m.yaml:4: the pack that has its row is not loaded: the program does not use its library, or the line of the pack says why)"} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("%s: no %q in:\n%s", command, want, stderr.String())
			}
		}
	}
}
