package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/packs"
)

// The library and the version of a pack that was not loaded can be what a lock file of the project says: they are made safe for
// the terminal.
func TestNoteNotLoadedSanitizes(t *testing.T) {
	const lib, version = "tele\x1b[2J", "9.0.0\x1b[31mX\x1b]0;t\a\u009b\u202e"
	for _, reason := range []string{packs.VersionOutsideVerified, packs.VersionUnknown, packs.NoUseInProgram} {
		var w strings.Builder
		noteNotLoaded(&w, &packs.Summary{NotLoaded: []packs.NotLoaded{{Pack: "dart/tele-replace", Reason: reason, Library: lib, Version: version}}})
		if got := w.String(); !strings.Contains(got, `tele\x1b[2J`) || strings.ContainsAny(got, "\x1b\a\u009b\u202e") {
			t.Errorf("%s: %q", reason, got)
		}
	}
}
