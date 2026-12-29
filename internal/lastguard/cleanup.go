package lastguard

import (
	"os"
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

// RemoveTree removes the directory p. A build can leave directories without the write right (cargo does), so the owner is
// given the rights on every directory under p first. A file needs none to be removed, and is not touched: its mode is
// also that of every other name it has (a hard link), inside p or not.
func RemoveTree(p string) error {
	return removeTree(p, nil)
}
