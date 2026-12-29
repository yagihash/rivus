package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// oldGoEnv is the environment of a run whose `go` on PATH is older than it is: a script that answers the question for the
// release tags, asked with GO111MODULE=off, with those of go1.24, and hands every other call to the real go. It cannot say
// which toolchain it would switch to, so rivus keeps to it (with OLDGO_SWITCHES it can, and the real go says it). With
// OLDGO_LIST_FAILS the listing of packages fails as a go of that version with GOTOOLCHAIN=local does.
func oldGoEnv(t *testing.T, more ...string) []string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for go is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := `#!/bin/sh
case "$GO111MODULE $*" in
"off "*context.ReleaseTags*) echo '[go1.1 go1.24]'; exit 0 ;;
esac
case "$OLDGO_SWITCHES $*" in
" env -json GOROOT") exit 1 ;;
esac
case "$OLDGO_LIST_FAILS $*" in
"1 list "*-json*) echo 'go: go.mod requires go >= 1.27 (running go 1.24; GOTOOLCHAIN=local)' >&2; exit 1 ;;
esac
exec '` + real + `' "$@"
`
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return append([]string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "GOWORK=off"}, more...)
}

func runWithEnv(t *testing.T, dir string, env []string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Stdin, cmd.Dir = noInput(), dir
	cmd.Env = append(os.Environ(), env...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		return ee.ExitCode(), stderr.String()
	}
	return 0, stderr.String()
}

const (
	// a package that imports the standard library, whose newer language the type check of an older go refuses
	usesStd    = "package main\n\nimport \"net/http\"\n\nfunc main() { http.ListenAndServe(\":1\", nil) }\n"
	usesNone   = "package ok\n\nfunc F() {}\n"
	typeError  = "package bad\n\nfunc F() { var x int = \"s\"; _ = x }\n"
	oldGoLine  = "rivus: the go command on PATH is go1.24, older than the go1.27 that go.mod asks for, so packages were not read: put go 1.27 or later on PATH\n"
	unreadLine = "were read and not built"
)

func TestNoPackageReadWritesNoGraphFile(t *testing.T) {
	t.Parallel()
	env := oldGoEnv(t)
	// the root has a test file only: a package of no file is no package that was read
	dir := writeFiles(t, map[string]string{"go.mod": "module m\n\ngo 1.27\n", "doc_test.go": "package m\n", "cmd/main.go": usesStd})
	for _, command := range [][]string{{"index"}, {"index", "-flow"}, {"analyze"}} {
		db := filepath.Join(t.TempDir(), "g.db")
		args := append(command, "-db", db, "./...")
		code, stderr := runWithEnv(t, dir, env, args...)
		if code != exitIncomplete || !strings.Contains(stderr, unreadLine) || strings.Count(stderr, oldGoLine) != 1 || !strings.Contains(stderr, db+" was not written") {
			t.Errorf("%v: exit %d\n%s", command, code, stderr)
		}
		if _, err := os.Stat(db); !os.IsNotExist(err) {
			t.Errorf("%v: a file was written (%v)", command, err)
		}
		// a file that is there is left as it was
		if err := os.WriteFile(db, []byte("before"), 0o644); err != nil {
			t.Fatal(err)
		}
		runWithEnv(t, dir, env, args...)
		if b, err := os.ReadFile(db); err != nil || string(b) != "before" {
			t.Errorf("%v: the file that was there is now %d bytes (%v)", command, len(b), err)
		}
	}
}

func TestOldGoIsNamedWhenItLeavesPackagesUnread(t *testing.T) {
	t.Parallel()
	old := oldGoEnv(t)
	files := map[string]string{"go.mod": "module m\n\ngo 1.27\n", "cmd/main.go": usesStd, "ok/ok.go": usesNone}
	partial := writeFiles(t, files)
	for _, c := range []struct {
		name   string
		env    []string
		code   int
		args   []string
		unread bool
		line   bool
	}{
		{"index, a part unread", old, 0, []string{"index"}, true, true},
		{"index -flow, a part unread", old, exitIncomplete, []string{"index", "-flow"}, true, true},
		{"analyze, a part unread", old, exitIncomplete, []string{"analyze"}, true, true},
		{"analyze -db, a part unread", old, exitIncomplete, []string{"analyze", "-db"}, true, true},
		{"index, a go that is new enough", nil, 0, []string{"index"}, false, false},
		{"analyze, a go that is new enough", nil, 0, []string{"analyze"}, false, false},
	} {
		args := c.args
		db := filepath.Join(t.TempDir(), "g.db")
		writes := args[0] == "index" || args[len(args)-1] == "-db"
		switch {
		case args[0] == "index":
			args = append(args, "-db", db)
		case writes:
			args = append(args, db)
		}
		code, stderr := runWithEnv(t, partial, c.env, append(args, "./...")...)
		if code != c.code || strings.Contains(stderr, unreadLine) != c.unread || strings.Contains(stderr, oldGoLine) != c.line || !c.line && strings.Contains(stderr, "on PATH") {
			t.Errorf("%s: exit %d, want %d\n%s", c.name, code, c.code, stderr)
		}
		if _, err := os.Stat(db); writes && err != nil {
			t.Errorf("%s: no file: %v", c.name, err)
		}
	}

	// the listing of the packages fails as a whole (GOTOOLCHAIN=local)
	code, stderr := runWithEnv(t, partial, oldGoEnv(t, "OLDGO_LIST_FAILS=1"), "analyze", "./...")
	if code != 1 || strings.Count(stderr, oldGoLine) != 1 {
		t.Errorf("a listing that fails: exit %d\n%s", code, stderr)
	}

	// an old go that is not why a package is unread is not named
	for name, files := range map[string]map[string]string{
		"a type error of the project's own":  {"go.mod": "module m\n\ngo 1.27\n", "bad/bad.go": typeError},
		"a module that asks for no newer go": {"go.mod": "module m\n\ngo 1.24\n", "cmd/main.go": usesStd},
	} {
		code, stderr := runWithEnv(t, writeFiles(t, files), old, "analyze", "./...")
		if code != exitIncomplete || !strings.Contains(stderr, unreadLine) || strings.Contains(stderr, "on PATH") {
			t.Errorf("%s: exit %d\n%s", name, code, stderr)
		}
	}
}

// A `go` on PATH that the toolchain of the module can be had from is not the one that reads the code.
func TestOldGoOnPathIsReplacedByTheModulesToolchain(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{"go.mod": "module m\n\ngo 1.27\n", "cmd/main.go": usesStd})
	switches := oldGoEnv(t, "OLDGO_SWITCHES=1")
	for _, args := range [][]string{{"analyze", "./..."}, {"index", "-db", filepath.Join(t.TempDir(), "g.db"), "./..."}, {"debug", "extract", "./..."}} {
		code, stderr := runWithEnv(t, dir, switches, args...)
		if code != 0 || strings.Contains(stderr, unreadLine) || strings.Contains(stderr, "on PATH") {
			t.Errorf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	// an untrusted read keeps to the `go` on PATH
	code, stderr := runWithEnv(t, dir, switches, "analyze", "-untrusted", "./...")
	if code != exitIncomplete || !strings.Contains(stderr, oldGoLine) {
		t.Errorf("-untrusted: exit %d\n%s", code, stderr)
	}
}

func TestOldGoIsNamedByTheReadsBesideTheLoad(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{"go.mod": "module m\n\ngo 1.27\n", "cmd/main.go": usesStd})
	for _, c := range []struct {
		args []string
		env  []string
		code int
	}{
		{[]string{"analyze", "-dep-depth", "1", "./..."}, oldGoEnv(t, "OLDGO_LIST_FAILS=1"), 1},
		{[]string{"debug", "extract", "./..."}, oldGoEnv(t, "OLDGO_LIST_FAILS=1"), 1},
	} {
		code, stderr := runWithEnv(t, dir, c.env, c.args...)
		if code != c.code || strings.Count(stderr, oldGoLine) != 1 {
			t.Errorf("%v: exit %d, want %d\n%s", c.args, code, c.code, stderr)
		}
	}
}

// A module that asks for a newer Go than rivus was built with is not type-checked, whatever `go` is on PATH: rivus is named.
func TestRivusBuiltWithAnOlderGoIsNamedWhenPackagesAreUnread(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for go is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	// a `go` of go1.99: its release tags, and go1.99 as the language of the module in what it lists
	bin := t.TempDir()
	script := `#!/bin/sh
case "$GO111MODULE $*" in
"off "*context.ReleaseTags*) echo '[go1.1 go1.99]'; exit 0 ;;
esac
case " $*" in
" env -json GOROOT") exit 1 ;;
" list "*-json*) '` + real + `' "$@" | sed 's/"GoVersion": "1\.[0-9.]*"/"GoVersion": "1.99"/'; exit 0 ;;
esac
exec '` + real + `' "$@"
`
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// the toolchain line is what asks for it: the real go, kept to itself, does not look at it
	dir := writeFiles(t, map[string]string{"go.mod": "module m\n\ngo 1.27\n\ntoolchain go1.99.0\n", "cmd/main.go": usesStd})
	env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "GOWORK=off", "GOTOOLCHAIN=local"}
	for _, args := range [][]string{{"analyze", "./..."}, {"debug", "extract", "./..."}} {
		_, stderr := runWithEnv(t, dir, env, args...)
		if !strings.Contains(stderr, "rivus: this rivus was built with go1.") || !strings.Contains(stderr, "older than the go1.99.0 that go.mod asks for") || strings.Contains(stderr, "on PATH") {
			t.Errorf("%v:\n%s", args, stderr)
		}
	}
}
