package main

import (
	"testing"
	"time"
)

// longVersionTimeouts is for a test that asks a fake extractor its version and does not check the time limit: on a busy macOS a script that was just
// written can take many seconds to start the first time. It writes variables of the package, so the test must not be parallel.
func longVersionTimeouts(t *testing.T) {
	t.Helper()
	oldRust, oldDart := rustVersionTimeout, dartVersionTimeout
	t.Cleanup(func() { rustVersionTimeout, dartVersionTimeout = oldRust, oldDart })
	rustVersionTimeout, dartVersionTimeout = 2*time.Minute, 2*time.Minute
}
