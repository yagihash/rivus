package lastguard

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// The name can change after it was looked at, so the change itself has to refuse all but a directory.
func TestChmodDirChangesOnlyADirectory(t *testing.T) {
	dir := t.TempDir()
	file, sub := filepath.Join(dir, "file"), filepath.Join(dir, "sub")
	write(t, file, 0o400)
	if err := os.Mkdir(sub, 0o500); err != nil {
		t.Fatal(err)
	}
	chmod(t, sub, 0)
	defer chmod(t, sub, 0o700)
	for name, to := range map[string]string{"tofile": file, "todir": sub} {
		if err := os.Symlink(to, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(file, filepath.Join(dir, "hard")); err != nil {
		t.Fatal(err)
	}
	parent, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(parent)
	for _, name := range []string{"file", "hard", "tofile", "todir"} {
		if err := chmodDir(parent, name, 0o700); err == nil {
			t.Errorf("chmodDir(%s) succeeded", name)
		}
	}
	wantMode(t, file, 0o400)
	wantMode(t, sub, 0)
	if err := chmodDir(parent, "sub", 0o700); err != nil {
		t.Fatal(err)
	}
	wantMode(t, sub, 0o700)
}
