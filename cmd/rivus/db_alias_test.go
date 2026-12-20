package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// -graph and -db name the same file: the same file in two spellings is one, another file is an error.
func TestDBAlias(t *testing.T) {
	t.Parallel()
	abs, _ := filepath.Abs("x.db")
	for _, c := range []struct {
		name, graph, db, want string
		fail                  bool
	}{
		{"graph only", "x.db", "", "x.db", false},
		{"db only", "", "x.db", "x.db", false},
		{"same", "x.db", "x.db", "x.db", false},
		{"dot slash", "x.db", "./x.db", "./x.db", false},
		{"absolute", abs, "x.db", "x.db", false},
		{"redundant", "a/../x.db", "x.db", "x.db", false},
		{"different", "x.db", "y.db", "", true},
		{"different directory", "a/x.db", "x.db", "", true},
	} {
		got, err := dbAlias(c.graph, c.db)
		if c.fail {
			if err == nil || !strings.Contains(err.Error(), "name different files") {
				t.Errorf("%s: want the error, got %q, %v", c.name, got, err)
			}
			continue
		}
		if err != nil || !samePath(got, c.want) {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

// analyze takes -db for -graph: the file it writes is the one of -graph, and both flags may be given when they name one file.
func TestAnalyzeDBIsGraph(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	a, b := filepath.Join(dir, "a.db"), filepath.Join(dir, "b.db")
	runIn(t, binary, dir, nil, "analyze", "-db", a, "./...")
	runIn(t, binary, dir, nil, "analyze", "-graph", b, "-db", "./b.db", "./...")
	for _, p := range []string{a, b} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("the file was not written: %v", err)
		}
	}
	if out := runFail(t, dir, "analyze", "-graph", a, "-db", b, "./..."); !strings.Contains(out, "name different files") {
		t.Errorf("two files: %s", out)
	}
}
