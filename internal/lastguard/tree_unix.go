//go:build darwin || linux

package lastguard

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// removeTree is RemoveTree; listed, if not nil, is called between the listing of a directory and the use of what was
// listed, for a test that changes it there.
func removeTree(p string, listed func(dir string)) error {
	if p == "" {
		return nil // filepath.Clean would make it the working directory
	}
	clean := filepath.Clean(p)
	// the directories above p are the caller's, and are followed; nothing from p down is
	if above, err := unix.Open(filepath.Dir(clean), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0); err == nil {
		grantTree(above, filepath.Base(clean), clean, listed)
		_ = unix.Close(above)
	}
	// RemoveAll removes by the descriptor of each parent, and removes a link rather than following it
	return os.RemoveAll(p)
}

// grantTree gives the owner the rights on name, a directory in parent, and on the directories under it. The names of a
// list may stand for something else by the time they are used, so each is taken from the descriptor of its parent and
// only as a directory: a link or a file is left as it is. A failure is left for the removal to report.
func grantTree(parent int, name, path string, listed func(dir string)) {
	grantDir(parent, name)
	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return
	}
	d := os.NewFile(uintptr(fd), path)
	defer d.Close()
	names, _ := d.Readdirnames(-1)
	if listed != nil {
		listed(path)
	}
	for _, n := range names {
		grantTree(fd, n, filepath.Join(path, n), listed)
	}
}
