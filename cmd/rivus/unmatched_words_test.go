package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// The line on stderr calls a row of a check or of how values move by what a model file says it with; `role` in the JSON
// keeps the name of the role.
func TestUnmatchedRoleWords(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", typeArgsLib)
	w.write("main.go", typeArgsMain)
	rep, stderr := analyzeRows(t, w,
		"  - function: example.com/tmp/lib.NoMove\n    moves: [{from: arg0, to: result}]\n"+
			"  - function: example.com/tmp/lib.NoCheck\n    adds_check: [{label: url.percent_encoded, at: result}]\n    moves: [{from: arg0, to: result}]\n"+
			sinkRow("example.com/tmp/lib.NoSink"))
	want := []string{"propagator example.com/tmp/lib.NoMove", "sanitizer example.com/tmp/lib.NoCheck", "sink example.com/tmp/lib.NoSink"}
	if got := unmatchedNames(rep); !slices.Equal(got, want) {
		t.Errorf("unmatched = %q, want %q", got, want)
	}
	for _, word := range []string{"moves example.com/tmp/lib.NoMove (", "check example.com/tmp/lib.NoCheck (", "sink example.com/tmp/lib.NoSink ("} {
		if !strings.Contains(stderr, word) {
			t.Errorf("stderr has no %q: %s", word, stderr)
		}
	}
}

// -rules takes model files and rule files, and its help says both.
func TestRulesHelpSaysModelFiles(t *testing.T) {
	t.Parallel()
	for name, flags := range map[string]func(*flag.FlagSet){
		"common":          func(fs *flag.FlagSet) { c := newCommon(); c.register(fs) },
		"models versions": func(fs *flag.FlagSet) { versionsFlags(fs) },
	} {
		fs := flag.NewFlagSet(name, flag.ContinueOnError)
		flags(fs)
		if got, want := fs.Lookup("rules").Usage, "additional model or rule file (repeatable)"; got != want {
			t.Errorf("%s: -rules says %q, want %q", name, got, want)
		}
	}
}

// A file of the project that is not read may be a model file or a rule file: the error does not say which.
func TestProjectFileNotReadSaysBothKinds(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		put  func(path string) error
		want string
	}{
		"a link": {func(path string) error { return os.Symlink(os.DevNull, path) }, "a project model or rule file is a symbolic link"},
		"a pipe": {func(path string) error { return syscall.Mkfifo(path, 0o600) }, "a project model or rule file is not a regular file"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newWorkspace(t)
			w.write("main/main.go", "package main\n\nfunc main() {}\n")
			dir := filepath.Join(w.dir, ".rivus", "rules")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := c.put(filepath.Join(dir, "p.yaml")); err != nil {
				t.Fatal(err)
			}
			_, _, stderr, err := runRemovals(t, w)
			if got := fmt.Sprint(stderr, err); err == nil || !strings.Contains(got, c.want) {
				t.Errorf("err %v, stderr %q, want %q", err, stderr, c.want)
			}
		})
	}
}
