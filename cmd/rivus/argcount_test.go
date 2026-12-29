package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// argCountCase is a run of a command with a number of arguments, how it ends, and what the standard error has to say.
type argCountCase struct {
	args      []string
	code      int
	stderrHas string
}

// argCountCases are the runs of each command of the table ("graph callers"). A command that takes any number of packages has no wrong
// number: its case checks that a run with arguments that cannot be read still says why. The graph commands are given a file that
// is not there, so that a check of the arguments that comes before the file is read is the one that speaks.
func argCountCases() map[string][]argCountCase {
	const noProject = "nothing to analyse"
	usage := func(name string) []argCountCase { return []argCountCase{{nil, exitUsage, "rivus " + name + " - "}} }
	packages := []argCountCase{{[]string{"a", "b"}, 1, noProject}}
	oneTarget := []argCountCase{{[]string{"-db", "none.db"}, 1, "needs one target"}, {[]string{"-db", "none.db", "a", "b"}, 1, "needs one target"}}
	// a command that takes no argument says what it drops, and ends as it does without it
	ignored := func(code int, args ...string) []argCountCase {
		return []argCountCase{{args, code, `takes no arguments; ignored: ["x"`}}
	}
	return map[string][]argCountCase{
		"sites": packages, "analyze": packages, "index": packages,
		"query":   {{[]string{"-sink", "s", "a", "b"}, 1, noProject}},
		"resolve": {{[]string{"a", "b"}, 1, "resolve needs -bookmarks"}},
		"diff": {
			{nil, exitUsage, "diff takes two arguments"},
			{[]string{"a"}, exitUsage, "diff takes two arguments"},
			{[]string{"a", "b", "c"}, exitUsage, "diff takes two arguments"},
		},
		"graph":             usage("graph"),
		"graph info":        ignored(1, "-db", "none.db", "x"),
		"graph callers":     oneTarget,
		"graph callees":     oneTarget,
		"graph impls":       oneTarget,
		"graph dispatchers": oneTarget,
		"graph places":      {{[]string{"-db", "none.db"}, 1, "needs one FILE"}, {[]string{"-db", "none.db", "a", "b"}, 1, "needs one FILE"}},
		"graph calls":       {{[]string{"-db", "none.db", "a"}, 1, "takes no argument"}},
		"graph path":        {{[]string{"-db", "none.db", "--from", "a", "--to", "b", "c"}, 1, "graph path needs --to"}},
		"models":            usage("models"),
		"models coverage":   packages,
		"models heavy":      packages,
		"models versions":   ignored(0, "x"),
		"setup":             usage("setup"),
		"setup rust":        ignored(1, "x"),
		"setup dart":        ignored(1, "x"),
		"cache":             usage("cache"),
		"cache list":        ignored(0, "x"),
		"cache clean":       ignored(1, "x", "-yes"),
		"debug":             usage("debug"),
		"debug extract":     {{[]string{"a", "b"}, 0, "not analysed"}},
		"skill":             usage("skill"),
		"skill check": {
			{nil, exitUsage, "skill check takes one argument"},
			{[]string{"a", "b"}, exitUsage, "skill check takes one argument"},
		},
		"completion":     usage("completion"),
		"completion zsh": {{[]string{"x"}, 1, "completion zsh takes no arguments"}},
		"version":        ignored(0, "x"),
	}
}

// No command ends without a word when the number of its arguments is not the one it takes. The commands are read from the table, so
// that one added to it has to be added here.
func TestEveryCommandSaysAWrongNumberOfArguments(t *testing.T) {
	t.Parallel()
	var table []string
	var walk func(cs []*command, prefix []string)
	walk = func(cs []*command, prefix []string) {
		for _, c := range cs {
			p := append(slices.Clone(prefix), c.name)
			table = append(table, strings.Join(p, " "))
			walk(c.sub, p)
		}
	}
	walk(commands, nil)
	cases := argCountCases()
	for name := range cases {
		if !slices.Contains(table, name) {
			t.Errorf("%q has cases here, and is not in the table of commands", name)
		}
	}
	for _, name := range table {
		if len(cases[name]) == 0 {
			t.Errorf("%q is in the table of commands, and has no case here", name)
		}
		for _, c := range cases[name] {
			cmd := exec.Command(binary, append(strings.Fields(name), c.args...)...)
			cmd.Dir, cmd.Stdin = t.TempDir(), noInput()
			// the cache commands look at an empty directory, and setup rust at a toolchain that it can neither use nor add to, so
			// it installs nothing
			cmd.Env = append(os.Environ(), "RIVUS_RUST_DATA_DIR="+t.TempDir(), "RIVUS_RUST_TOOLCHAIN_DIR="+t.TempDir())
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err := cmd.Run()
			code := 0
			if err != nil {
				var ee *exec.ExitError
				if !errors.As(err, &ee) {
					t.Fatalf("rivus %s %v: %v", name, c.args, err)
				}
				code = ee.ExitCode()
			}
			if code != c.code || !strings.Contains(stderr.String(), c.stderrHas) {
				t.Errorf("rivus %s %v: exit %d, want %d with %q on the standard error:\n%s", name, c.args, code, c.code, c.stderrHas, stderr.String())
			}
		}
	}
}
