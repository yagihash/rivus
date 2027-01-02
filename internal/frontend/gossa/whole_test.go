package gossa

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"
)

// A module is read as a whole only when all of it was asked for at its root, and no module that may import its
// internal/ directories lies below it.
func TestWholeModules(t *testing.T) {
	root := t.TempDir()
	below := func(module string) string {
		dir := t.TempDir()
		write := func(at, path string) {
			if err := os.MkdirAll(at, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(at, "go.mod"), []byte("module "+path+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write(dir, "ex.com/m")
		write(filepath.Join(dir, "tools"), module)
		return dir
	}
	for _, c := range []struct {
		name     string
		dir      string
		patterns []string
		whole    bool
	}{
		{"all of it", root, []string{"./..."}, true},
		{"by its path", root, []string{"ex.com/m/..."}, true},
		{"a part", root, []string{"./internal/...", "./cmd/..."}, false},
		{"a module below that may import it", below("ex.com/m/tools"), []string{"./..."}, false},
		{"a module below that may not", below("ex.com/tools"), []string{"./..."}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkgs := []*packages.Package{{Module: &packages.Module{Path: "ex.com/m", Dir: c.dir, Main: true}}}
			if got := slices.Contains(wholeModules(c.dir, c.patterns, pkgs), "ex.com/m"); got != c.whole {
				t.Errorf("whole = %v, want %v", got, c.whole)
			}
		})
	}
	// go.work loads the module below too: its calls are seen
	dir := below("ex.com/m/tools")
	both := []*packages.Package{
		{Module: &packages.Module{Path: "ex.com/m", Dir: dir, Main: true}},
		{Module: &packages.Module{Path: "ex.com/m/tools", Dir: filepath.Join(dir, "tools"), Main: true}},
	}
	if !slices.Contains(wholeModules(dir, []string{"./..."}, both), "ex.com/m") {
		t.Error("the module below is loaded, and the module is not whole")
	}
	// a directory under the module is not its root
	pkgs := []*packages.Package{{Module: &packages.Module{Path: "ex.com/m", Dir: root, Main: true}}}
	if got := wholeModules(filepath.Join(root, "sub"), []string{"./..."}, pkgs); len(got) != 0 {
		t.Errorf("below the root: %v", got)
	}
}
