package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillCheck(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	skill := func(ref string) string {
		return "---\nname: rivus\nmetadata:\n  github-ref: " + ref + "\n---\n# body\n"
	}
	cases := []struct {
		name  string
		body  string // "" with missing: the file does not exist
		stamp string
		want  int // exit code; -1: an error that is not a result
	}{
		{"same", skill("v0.1.0"), "0.1.0", 0},
		{"patch differs", skill("v0.1.0"), "0.1.7", 0},
		{"ref with refs/tags and v in stamp", skill("refs/tags/v0.1.2"), "v0.1.0", 0},
		{"minor differs", skill("v0.1.0"), "0.2.0", exitSkillMismatch},
		{"major differs", skill("v1.1.0"), "0.1.0", exitSkillMismatch},
		{"no github-ref", "---\nname: rivus\n---\nbody\n", "0.1.0", exitSkillUnknown},
		{"ref is a branch", skill("main"), "0.1.0", exitSkillUnknown},
		{"ref is an unquoted number (0.1)", skill("0.1"), "0.1.0", exitSkillUnknown},
		{"ref is a list", skill("[v0.1.0]"), "0.1.0", exitSkillUnknown},
		{"ref is an empty value", skill("null"), "0.1.0", exitSkillUnknown},
		{"empty stamp", skill("v0.1.0"), "", exitSkillUnknown},
		{"no frontmatter", "# body\n", "0.1.0", -1},
		{"frontmatter not closed", "---\nname: x\n", "0.1.0", -1},
		{"frontmatter broken", "---\nname: [x\nmetadata: {\n---\n", "0.1.0", -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			err := skillCheck(write("SKILL.md", c.body), c.stamp, &out)
			checkSkillErr(t, err, c.want, out.String())
		})
	}
	t.Run("unreadable", func(t *testing.T) {
		var out bytes.Buffer
		err := skillCheck(filepath.Join(dir, "none", "SKILL.md"), "0.1.0", &out)
		checkSkillErr(t, err, -1, out.String())
	})
}

func checkSkillErr(t *testing.T, err error, want int, out string) {
	t.Helper()
	if want == -1 {
		var sr *skillResult
		if err == nil || errors.As(err, &sr) || exitCode(err) != 1 || out != "" {
			t.Fatalf("want an error (exit 1) and no line, got err=%v out=%q", err, out)
		}
		return
	}
	if got := 0; err != nil {
		got = exitCode(err)
		if got != want {
			t.Fatalf("exit code %d, want %d (%v)", got, want, err)
		}
	} else if want != 0 {
		t.Fatalf("exit code 0, want %d", want)
	}
	if bytes.Count([]byte(out), []byte("\n")) != 1 {
		t.Fatalf("want one line, got %q", out)
	}
}

func TestSkillCheckUsage(t *testing.T) {
	err := runSkillCheck(nil)
	if exitCode(err) != exitUsage || !strings.Contains(err.Error(), "takes one argument") {
		t.Fatalf("no argument: %v", err)
	}
}

func TestSkillHelp(t *testing.T) {
	var b bytes.Buffer
	fs := flag.NewFlagSet("skill check", flag.ContinueOnError)
	fs.SetOutput(&b)
	sidesOf(fs).header = skillCheckUsage
	old := usageOf
	t.Cleanup(func() { usageOf = old })
	usageOf = fs
	printUsage()
	for _, w := range []string{"SKILL.md", "10 ", "11 ", "  1 ", "  0 "} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("help lacks %q: %s", w, b.String())
		}
	}
	if u := groupUsage(find(commands, "skill")); strings.Contains(u, "[packages]") || !strings.Contains(u, "[SKILL.md]") {
		t.Errorf("group usage: %s", u)
	}
}

// The path of the file is said on the standard output; no control character of it gets there.
func TestSkillCheckLineHasNoControlCharacter(t *testing.T) {
	p := filepath.Join(t.TempDir(), "S"+hostile+".md")
	if err := os.WriteFile(p, []byte("---\nname: rivus\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	checkSkillErr(t, skillCheck(p, "0.1.0", &out), exitSkillUnknown, out.String())
	if got := out.String(); strings.ContainsAny(got, "\x1b\x07\u202e") || !strings.Contains(got, `S\x1b]0;owned\x07\x1b[2J name\u202e.md`) {
		t.Errorf("%q", got)
	}
}
