//go:build darwin || linux

package lastguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// write makes a file of the mode, with the directories above it.
func write(t *testing.T, path string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	chmod(t, path, mode)
}

func chmod(t *testing.T, path string, mode fs.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func wantMode(t *testing.T, path string, mode fs.FileMode) {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != mode {
		t.Errorf("mode of %s = %o, want %o", path, got, mode)
	}
}

func wantGone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s is still there: %v", path, err)
	}
}

func TestRemoveTreeWithoutRights(t *testing.T) {
	for _, mode := range []fs.FileMode{0o500, 0o300, 0o100, 0o000} {
		t.Run(mode.String(), func(t *testing.T) {
			tree := filepath.Join(t.TempDir(), "tree")
			inner := filepath.Join(tree, "a", "b")
			write(t, filepath.Join(inner, "file"), 0o400)
			write(t, filepath.Join(tree, "a", "none"), 0o000)
			for _, d := range []string{inner, filepath.Dir(inner), tree} {
				chmod(t, d, mode)
			}
			if err := RemoveTree(tree); err != nil {
				t.Fatal(err)
			}
			wantGone(t, tree)
		})
	}
}

// A file has one mode under all of its names, so a name in the tree must not change the file that is also outside.
func TestRemoveTreeLeavesTheModeOfAHardLink(t *testing.T) {
	dir := t.TempDir()
	outside, tree := filepath.Join(dir, "outside"), filepath.Join(dir, "tree")
	write(t, outside, 0o400)
	write(t, filepath.Join(tree, "other"), 0o600)
	if err := os.Link(outside, filepath.Join(tree, "linked")); err != nil {
		t.Fatal(err)
	}
	chmod(t, tree, 0o500)
	if err := RemoveTree(tree); err != nil {
		t.Fatal(err)
	}
	wantGone(t, tree)
	wantMode(t, outside, 0o400)
}

// What a list named can be something else by the time it is used.
func TestRemoveTreeWhatWasListedIsReplaced(t *testing.T) {
	swaps := map[string]func(outFile, outDir, entry string) error{
		"a link to a file":      func(f, _, entry string) error { return os.Symlink(f, entry) },
		"a link to a directory": func(_, d, entry string) error { return os.Symlink(d, entry) },
		"a hard link":           func(f, _, entry string) error { return os.Link(f, entry) },
	}
	for name, swap := range swaps {
		for _, was := range []string{"file", "directory"} {
			t.Run(was+" to "+name, func(t *testing.T) {
				dir := t.TempDir()
				outFile, outDir := filepath.Join(dir, "outfile"), filepath.Join(dir, "outdir")
				write(t, outFile, 0o400)
				write(t, filepath.Join(outDir, "kept"), 0o400)
				chmod(t, outDir, 0o500)
				defer chmod(t, outDir, 0o700)
				tree := filepath.Join(dir, "tree")
				entry := filepath.Join(tree, "entry")
				if was == "file" {
					write(t, entry, 0o400)
				} else {
					if err := os.MkdirAll(entry, 0o700); err != nil {
						t.Fatal(err)
					}
					chmod(t, entry, 0o500)
				}

				swapped := false
				err := removeTree(tree, func(listed string) {
					if listed != tree {
						return
					}
					if err := os.Remove(entry); err != nil {
						t.Fatal(err)
					}
					if err := swap(outFile, outDir, entry); err != nil {
						t.Fatal(err)
					}
					swapped = true
				})
				if err != nil {
					t.Fatal(err)
				}
				if !swapped {
					t.Fatal("nothing was replaced")
				}
				wantGone(t, tree)
				wantMode(t, outFile, 0o400)
				wantMode(t, outDir, 0o500)
				wantMode(t, filepath.Join(outDir, "kept"), 0o400)
			})
		}
	}
}

// A link given as the tree is removed as a link.
func TestRemoveTreeOfALink(t *testing.T) {
	dir := t.TempDir()
	outDir, link := filepath.Join(dir, "outdir"), filepath.Join(dir, "link")
	if err := os.Mkdir(outDir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer chmod(t, outDir, 0o700)
	if err := os.Symlink(outDir, link); err != nil {
		t.Fatal(err)
	}
	if err := RemoveTree(link); err != nil {
		t.Fatal(err)
	}
	wantGone(t, link)
	wantMode(t, outDir, 0o500)
}

// An empty path names nothing: it is not the working directory.
func TestRemoveTreeOfNoPath(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o500); err != nil {
		t.Fatal(err)
	}
	defer chmod(t, sub, 0o700)
	t.Chdir(dir)
	if err := RemoveTree(""); err != nil {
		t.Fatal(err)
	}
	wantMode(t, sub, 0o500)
}
