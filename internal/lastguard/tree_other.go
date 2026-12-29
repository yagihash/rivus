//go:build !darwin && !linux

package lastguard

import "os"

// removeTree is RemoveTree: here no directory needs a right before it is removed, and os.RemoveAll handles the files
// that are read-only.
func removeTree(p string, _ func(dir string)) error {
	return os.RemoveAll(p)
}
