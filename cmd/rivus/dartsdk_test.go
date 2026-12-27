package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The version of the SDK in the key of an executable comes from the `version` file of the SDK, and from `dart --version` for a `dart` that
// is not in one (a wrapper script). (Not parallel: it runs scripts that it has just written, which Linux can refuse while other tests fork.)
func TestDartSDKVersion(t *testing.T) {
	src, _ := filepath.Abs("../../extractor/dart")
	const says = "echo 'Dart SDK version: 9.8.7-1.0.dev (dev) (Tue) on \"linux_x64\"'"
	for _, c := range []struct {
		name, script, file, want string
	}{
		{name: "a wrapper with no version file", script: says, want: "9.8.7-1.0.dev"},
		{name: "after other output, on the standard error", script: "echo installing; " + says + " >&2", want: "9.8.7-1.0.dev"},
		{name: "the version file comes first", script: says, file: "1.2.3\n", want: "1.2.3"},
		{name: "no version in the output", script: "echo hello"},
		{name: "a failed command", script: says + "; exit 1"},
		{name: "not a file name", script: "echo 'Dart SDK version: ../../x'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sdk := t.TempDir()
			dart := filepath.Join(sdk, "bin", "dart")
			if err := os.Mkdir(filepath.Dir(dart), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dart, []byte("#!/bin/sh\n[ \"$1\" = --version ] || exit 2\n"+c.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			if c.file != "" {
				if err := os.WriteFile(filepath.Join(sdk, "version"), []byte(c.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			key, err := dartExeKey(src, dart)
			if c.want == "" {
				if err == nil || !strings.Contains(err.Error(), "has no version file") {
					t.Errorf("key %q, error %v: want the error of a missing version file", key, err)
				}
				return
			}
			if err != nil || !strings.Contains(key, "-"+c.want+"-") {
				t.Errorf("key %q, error %v: want the version %s", key, err, c.want)
			}
		})
	}
}
