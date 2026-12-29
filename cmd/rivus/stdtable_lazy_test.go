package main

import (
	"flag"
	"path/filepath"
	"testing"
)

// The table of the standard library that a user's file changes is for the Go extractor alone: it is made once where Go
// code is read, and not where none is.
func TestStdTableIsMadeOnlyToReadGo(t *testing.T) {
	ir := func(lang, name string) []string {
		base := filepath.Join("..", "..", "testdata", "ir", name)
		return []string{"-ir", base + ".jsonl", "-rules", base + "_rules.yaml", "-rules", base + "_rules.rules.yaml"}
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "c.go"), "package c\n\nfunc F() {}\n")
	row := filepath.Join(dir, "row.yaml")
	write(t, row, "model: example/m\nlanguage: go\nentries:\n  - function: example.com/c.F\n    moves: none\n")
	other := filepath.Join(dir, "other.yaml")
	write(t, other, "model: example/n\nlanguage: go\nentries:\n  - function: example.com/c.G\n    moves: none\n")
	for _, c := range []struct {
		name string
		args []string
		want int
	}{
		{"dart", ir("dart", "dart_exceptions"), 0},
		{"rust", ir("rust", "rust_bool_branch"), 0},
		{"go", []string{"-C", dir, "-rules", row, "-rules", other}, 1},
		{"go without a file", []string{"-C", dir}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
			o := withRun(analyzeOpts{})
			o.register(fs)
			if err := fs.Parse(append([]string{"-no-project-rules"}, c.args...)); err != nil {
				t.Fatal(err)
			}
			if _, err := o.analyzeOnce([]string{"./..."}); err != nil {
				t.Fatal(err)
			}
			if o.stdTables != c.want {
				t.Errorf("the table was made %d times, want %d", o.stdTables, c.want)
			}
		})
	}
}
