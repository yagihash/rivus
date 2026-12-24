package lastguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// What a run would leave behind when the guard ends it, as its deferred calls do not happen. It is paths and not functions
// to call: a list of functions that any part of rivus adds to is a call that reaches all of them, with all that they
// hold, and the analysis of rivus by itself then takes several times the memory.
var cleanups = struct {
	sync.Mutex
	next int
	m    map[int]string
}{m: map[int]string{}}

// RemoveOnEnd has the guard remove path when it ends the process: a directory with all that is in it, or a regular file.
// (A link, a pipe or a device is left.) The function that is returned takes path off again, once the run has removed it
// by itself.
func RemoveOnEnd(path string) (release func()) {
	cleanups.Lock()
	defer cleanups.Unlock()
	cleanups.next++
	n := cleanups.next
	cleanups.m[n] = path
	return func() {
		cleanups.Lock()
		defer cleanups.Unlock()
		delete(cleanups.m, n)
	}
}

func cleanUp() {
	cleanups.Lock()
	defer cleanups.Unlock()
	for _, path := range cleanups.m {
		remove(path)
	}
}

// remove removes a directory or a regular file; a failure has no one left to handle it.
func remove(path string) {
	fi, err := os.Lstat(path)
	switch {
	case err != nil:
	case fi.IsDir():
		_ = RemoveTree(path)
	case fi.Mode().IsRegular():
		_ = os.Remove(path)
	}
}

// RemoveTree removes the directory p. A build can leave files and directories without the write right (cargo does), so
// the right is given to what is under p first (links are not followed).
func RemoveTree(p string) error {
	_ = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || d.Type().IsRegular() {
			if fi, err := d.Info(); err == nil {
				_ = os.Chmod(path, fi.Mode().Perm()|0o700)
			}
		}
		return nil
	})
	return os.RemoveAll(p)
}
