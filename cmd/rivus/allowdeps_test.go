package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A directory of -allow-deps-under that is not there is refused the same way for every language, before any code is read
// (none of the runs has an extractor or a project to read).
func TestAllowDepsUnderThatIsNoDirectoryIsRefused(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	file := filepath.Join(root, "file")
	writeTestFile(t, file, "")
	for _, command := range []string{"analyze", "sites"} {
		for _, lang := range []string{"go", "dart", "rust"} {
			for _, bad := range []string{filepath.Join(root, "missing"), file, ""} {
				cmd := exec.Command(binary, command, "-lang", lang, "-allow-deps-under", root, "-allow-deps-under", bad, "-C", root)
				var stdout, stderr strings.Builder
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				var exit *exec.ExitError
				if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
					t.Errorf("%s -lang %s %q: %v, want exit code 1", command, lang, bad, err)
				}
				want := "rivus: -allow-deps-under \"" + bad + "\": there is no directory of that path"
				if !strings.Contains(stderr.String(), want) || stdout.Len() != 0 {
					t.Errorf("%s -lang %s %q: stdout %q, stderr %q", command, lang, bad, stdout.String(), stderr.String())
				}
			}
		}
	}
}
