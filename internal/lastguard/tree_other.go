//go:build !darwin && !linux

package lastguard

import "os"

// removeTree is RemoveTree on a system that rivus is not released for: no rights are given here, so a directory without
// the write right is reported by os.RemoveAll instead of removed (Windows needs none; os.RemoveAll handles its
// read-only files).
func removeTree(p string, _ func(dir string)) error {
	return os.RemoveAll(p)
}
