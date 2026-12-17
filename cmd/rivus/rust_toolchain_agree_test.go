//go:build darwin || linux

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Whether a toolchain has the rust-std of a target is judged in two places: checkToolchainTarget here and target_ok in the extractor
// (extractor/rust/src/main.rs). This puts the same fake toolchain in front of both and wants the same answer, so that one cannot change alone.
// The extractor asks `rustc --print target-libdir`, so a fake rustc on PATH answers from the fake toolchain.
func TestRustStdJudgmentAgreesWithTheExtractor(t *testing.T) {
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	const has, lacks, empty = "aarch64-apple-darwin", "x86_64-unknown-linux-gnu", "wasm32-unknown-unknown"
	tc := fakeToolchain(t, has)
	if err := os.MkdirAll(filepath.Join(tc, "lib", "rustlib", empty, "lib"), 0o755); err != nil { // a rust-std directory with nothing in it
		t.Fatal(err)
	}
	fake := t.TempDir()
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"*sysroot*) echo '" + tc + "';;\n" +
		"*target-libdir*) while [ $# -gt 0 ]; do [ \"$1\" = --target ] && t=$2; shift; done; echo '" + tc + "/lib/rustlib/'\"$t\"'/lib';;\n" +
		"*) exit 1;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(fake, "rustc"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		target string
		ok     bool
	}{{has, true}, {lacks, false}, {empty, false}} {
		t.Run(tt.target, func(t *testing.T) {
			goOK := checkToolchainTarget(tc, tt.target) == nil
			cmd := exec.Command(bin, t.TempDir())
			cmd.Env = append(os.Environ(), "PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"), "RIVUS_RUST_TARGET="+tt.target, "RIVUS_RUST_DIRECT=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			_ = cmd.Run() // past the check the run fails for lack of a project, which is not what is asked here
			extractorOK := !strings.Contains(stderr.String(), "the standard library of the target")
			if goOK != tt.ok || extractorOK != tt.ok {
				t.Errorf("target %s: want ok=%v, checkToolchainTarget ok=%v, extractor ok=%v\nextractor stderr:\n%s", tt.target, tt.ok, goOK, extractorOK, stderr.String())
			}
		})
	}
}
