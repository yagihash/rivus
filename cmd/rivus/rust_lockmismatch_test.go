//go:build darwin || linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The advice for a Cargo.lock that does not fit is tied to the words that cargo really says: testdata/rust-lock-mismatch has a path
// dependency that its Cargo.lock does not list, `cargo fetch --locked` (the command of the fetch stage) fails on it, and the
// standard error of that run (not a sentence written by hand) gets the advice.
//
// It runs without RIVUS_RUST too: it only needs a cargo, which it takes from the PATH (or from RIVUS_RUST_TOOLCHAIN_DIR), and it
// skips (or fails under RIVUS_REQUIRE_RUST) only when there is none.
func TestLockMismatchOfAFixtureGetsTheAdvice(t *testing.T) {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		if tc := os.Getenv("RIVUS_RUST_TOOLCHAIN_DIR"); tc != "" {
			cargo = filepath.Join(tc, "bin", "cargo")
		} else {
			skipOrFail(t, "RIVUS_RUST")
		}
	}
	src, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-lock-mismatch"))
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(src, "Cargo.lock"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(cargo, "fetch", "--locked", "--manifest-path", filepath.Join(src, "Cargo.toml"))
	cmd.Env = append(os.Environ(), "CARGO_HOME="+t.TempDir(), "CARGO_NET_OFFLINE=true")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("cargo fetch --locked passed on a lock that does not fit:\n%s", out)
	}
	if after, _ := os.ReadFile(filepath.Join(src, "Cargo.lock")); string(after) != string(before) {
		t.Errorf("cargo changed the Cargo.lock of the fixture")
	}
	h := rustFailureHint("fetch", defaultRustTarget, defaultRustTarget, string(out))
	if !strings.Contains(h, "cargo update --workspace") {
		t.Errorf("no advice for the real failure of cargo:\n%s\nhint: %q", out, h)
	}
}
