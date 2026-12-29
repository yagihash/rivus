package main

import (
	"strings"
	"testing"
)

// The JSON index and the flags of its time are gone: each of them is an unknown flag, not a flag that is ignored.
func TestRemovedFlagsAreRefused(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"index", "-taint"},
		{"index", "-o", "x.json"},
		{"index", "-graph", "x.db"},
		{"analyze", "-graph", "x.db"},
		{"graph", "info", "-graph", "x.db"},
		{"query", "-index", "x.json", "-sink", "a.B"},
		{"resolve", "-index", "x.json", "-bookmarks", "b.json"},
		{"models", "coverage", "-index", "x.json"},
	} {
		if out := runFail(t, dir, exitUsage, args...); !strings.Contains(out, "flag provided but not defined") {
			t.Errorf("%v: want an unknown flag, got %s", args, out)
		}
	}
}
