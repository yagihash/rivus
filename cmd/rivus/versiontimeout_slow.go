//go:build slowversion

package main

import "time"

// A test that asks a fake extractor through a built binary builds it with the tag slowversion (the binary that is shipped does not have it): on a busy
// macOS a script that was just written can take many seconds to start the first time, and the time limit is not what such a test checks.
func init() {
	rustVersionTimeout, dartVersionTimeout = 2*time.Minute, 2*time.Minute
}
