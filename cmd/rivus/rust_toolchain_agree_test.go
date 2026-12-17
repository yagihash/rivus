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
			extractorOK := extractorAcceptsToolchain(stderr.String())
			if goOK != tt.ok || extractorOK != tt.ok {
				t.Errorf("target %s: want ok=%v, checkToolchainTarget ok=%v, extractor ok=%v\nextractor stderr:\n%s", tt.target, tt.ok, goOK, extractorOK, stderr.String())
			}
		})
	}
}

// Whether the extractor got past the toolchain and rust-std stages. It is told by the next stage's own words: the run of cargo, which in a
// directory with no project ends as "rivus-rust: cargo check failed". Not seeing the toolchain words is not enough: a failure before them
// (the scratch directory, the RIVUS_RUST_TARGET check) says other words and would be read as a pass. The refusals stay as a second guard.
func extractorAcceptsToolchain(stderr string) bool {
	if strings.Contains(stderr, "rivus-rust: the toolchain") || strings.Contains(stderr, "the standard library of the target") {
		return false
	}
	return strings.Contains(stderr, "rivus-rust: cargo check failed")
}

func TestExtractorAcceptsToolchainReadsAFailureBeforeTheRustStdStage(t *testing.T) {
	for _, tt := range []struct {
		name, stderr string
		want         bool
	}{
		{"sysroot stage", "rivus-rust: the toolchain nightly-x is needed (boom); install it:\n", false},
		{"rust-std stage", "rivus-rust: the standard library of the target t is needed\n", false},
		{"scratch directory", "rivus-rust: cannot make a directory to work in: boom\n", false},
		{"scratch fragments", "rivus-rust: cannot make /x/fragments: boom\n", false},
		{"target check", "rivus-rust: RIVUS_RUST_TARGET=\"-x\" is not a target triple (letters, digits only)\n", false},
		{"no output", "", false},
		// The cargo stage was entered but cargo itself did not start. Only a cargo that ran and failed ("cargo check failed") is past the checks.
		{"cargo cannot start", "rivus-rust: cannot run cargo: No such file or directory (os error 2)\n", false},
		{"past the checks", "error: could not find `Cargo.toml` in `/x` or any parent directory\nrivus-rust: cargo check failed (exit status: 101): the code has to compile\n", true},
	} {
		if got := extractorAcceptsToolchain(tt.stderr); got != tt.want {
			t.Errorf("%s: extractorAcceptsToolchain = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A rustc that cannot even say its sysroot: the extractor stops before the rust-std stage, so it did not accept the toolchain, though it never
// said anything about the standard library.
func TestExtractorRejectsABrokenToolchain(t *testing.T) {
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "rustc"), []byte("#!/bin/sh\necho broken >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, t.TempDir())
	cmd.Env = append(os.Environ(), "PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"), "RIVUS_RUST_TARGET=aarch64-apple-darwin", "RIVUS_RUST_DIRECT=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	_ = cmd.Run()
	if strings.Contains(stderr.String(), "the standard library of the target") {
		t.Fatalf("the extractor reached the rust-std stage; the case does not test the earlier stage:\n%s", stderr.String())
	}
	if extractorAcceptsToolchain(stderr.String()) {
		t.Errorf("a broken toolchain was read as ok\nextractor stderr:\n%s", stderr.String())
	}
}
