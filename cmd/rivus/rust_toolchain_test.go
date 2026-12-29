//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeToolchain is a toolchain directory that has the rust-std of the targets named (and nothing else).
func fakeToolchain(t *testing.T, targets ...string) string {
	t.Helper()
	tc := filepath.Join(t.TempDir(), "rustup", "toolchains", pinnedToolchain+"-fake")
	for _, tg := range targets {
		if err := os.MkdirAll(filepath.Join(tc, "lib", "rustlib", tg, "lib"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tc, "lib", "rustlib", tg, "lib", "libcore.rlib"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(tc, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	return tc
}

// A toolchain that RIVUS_RUST_TOOLCHAIN_DIR names and that has no rust-std of the target stops the run before the fetch and the sandbox, and the
// words name that directory, the missing target, and how to add it to that toolchain.
func TestMissingRustStdIsSaidBeforeTheFetch(t *testing.T) {
	tc := fakeToolchain(t, "aarch64-apple-darwin")
	t.Setenv("RIVUS_RUST_TOOLCHAIN_DIR", tc)
	t.Setenv("RIVUS_RUST_DATA_DIR", t.TempDir())
	old := sandboxAvailable
	sandboxAvailable = func() error { return nil }
	t.Cleanup(func() { sandboxAvailable = old })

	proj := t.TempDir()
	os.MkdirAll(filepath.Join(proj, "src"), 0o755)
	os.WriteFile(filepath.Join(proj, "Cargo.toml"), []byte("[package]\nname = \"p\"\nversion = \"0.0.0\"\nedition = \"2021\"\n[workspace]\n"), 0o644)
	os.WriteFile(filepath.Join(proj, "src", "lib.rs"), []byte("pub fn f() {}\n"), 0o644)
	os.WriteFile(filepath.Join(proj, "Cargo.lock"), []byte("version = 4\n\n[[package]]\nname = \"p\"\nversion = \"0.0.0\"\n"), 0o644)
	script := filepath.Join(t.TempDir(), "rivus-rust")
	os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755)

	var errbuf bytes.Buffer
	iso := &isolationOpts{extractor: []string{script}, timeout: time.Minute, stderr: &errbuf}
	_, err := iso.extractRustSandboxedTo(context.Background(), proj, []string{"--no-deps", proj}, nil)
	if err == nil {
		t.Fatal("a toolchain without the rust-std of the target must stop the run")
	}
	var tcErr *toolchainError
	if !errors.As(err, &tcErr) {
		t.Fatalf("not the error of the toolchain: %v", err)
	}
	for _, want := range []string{tc, "RIVUS_RUST_TOOLCHAIN_DIR", defaultRustTarget, "RUSTUP_HOME=" + rustupHomeOf(tc) + " rustup target add " + defaultRustTarget, "aarch64-apple-darwin"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the message lacks %q:\n%v", want, err)
		}
	}
	if strings.Contains(errbuf.String(), "fetching") || strings.Contains(errbuf.String(), "extracting rust") {
		t.Errorf("something was started before the toolchain was checked:\n%s", errbuf.String())
	}
}

func TestToolchainWithTheTargetPasses(t *testing.T) {
	tc := fakeToolchain(t, defaultRustTarget, "aarch64-apple-darwin")
	if err := checkToolchainTarget(tc, defaultRustTarget); err != nil {
		t.Error(err)
	}
	// -isolation-env chooses the target; the last one wins, and an empty one is the default
	if got := rustTargetOf([]string{"A=1", "RIVUS_RUST_TARGET=aarch64-apple-darwin"}); got != "aarch64-apple-darwin" {
		t.Errorf("target %q", got)
	}
	if got := rustTargetOf([]string{"RIVUS_RUST_TARGET=x", "RIVUS_RUST_TARGET="}); got != defaultRustTarget {
		t.Errorf("target %q, want the default", got)
	}
	tc2 := fakeToolchain(t, "aarch64-apple-darwin")
	if err := checkRustToolchain("/bin/sh", tc2, []string{"RIVUS_RUST_TARGET=aarch64-apple-darwin"}); err != nil {
		t.Errorf("a toolchain that has the chosen target: %v", err)
	}
}

// An extractor that is not a binary linked to a librustc_driver (a script) is not judged by its toolchain.
func TestExtractorWithoutDriverFitsAnyToolchain(t *testing.T) {
	script := filepath.Join(t.TempDir(), "x")
	os.WriteFile(script, []byte("#!/bin/sh\n"), 0o755)
	if err := checkExtractorFitsToolchain(script, fakeToolchain(t)); err != nil {
		t.Error(err)
	}
}

// The error of the toolchain is not "built from another source": the version call leaves it to the extraction, which says it.
func TestToolchainErrorIsNotAMismatchOfSource(t *testing.T) {
	c := judgeExtractor(langRust, "/x/rivus-rust", "", &toolchainError{"the extractor cannot start"}, "abc")
	if c.Match != matchUnchecked || extractorWarning(c) != "" {
		t.Errorf("%+v: no warning that says to build it again", c)
	}
}

// otherHost is a machine whose target is not defaultRustTarget: the tests of the hint name the machine, so they do not depend on the one they run on.
const otherHost = "aarch64-unknown-linux-gnu"

func TestRustFailureHint(t *testing.T) {
	cc := "error occurred in cc-rs: failed to find tool \"x86_64-linux-gnu-gcc\": No such file or directory (os error 2)\nrivus-rust: cargo check failed (exit status: 101): the code has to compile"
	h := rustFailureHint("extract", defaultRustTarget, otherHost, cc)
	for _, want := range []string{"x86_64-linux-gnu-gcc", "RIVUS_RUST_TARGET=", "-isolation-env", "not an error of the code"} {
		if !strings.Contains(h, want) {
			t.Errorf("hint lacks %q: %s", want, h)
		}
	}
	if h := rustFailureHint("extract", defaultRustTarget, otherHost, "ToolNotFound: cc"); h == "" {
		t.Error("ToolNotFound has a hint")
	}
	if h := rustFailureHint("extract", defaultRustTarget, otherHost, "error[E0308]: mismatched types"); h != "" {
		t.Errorf("an error of the code has no hint: %s", h)
	}
	if h := rustFailureHint("extract", defaultRustTarget, otherHost, "failed to find tool \"x\x1b[31m\""); strings.Contains(h, "\x1b") {
		t.Errorf("a control character got into the hint: %q", h)
	}
}

// The words of the hint depend on the stage that failed and the target that was chosen; the words about the toolchain depend on the name of its directory.
func TestRustFailureHintByStageAndTarget(t *testing.T) {
	cc := "failed to find tool \"cc\""
	const same = "already the one of this machine"
	tests := []struct {
		name, stage, target, host string
		has, lacks                []string
	}{
		{"fetch has no hint", "fetch", defaultRustTarget, otherHost, nil, []string{"rivus:"}},
		{"default target", "extract", defaultRustTarget, otherHost, []string{"(" + defaultRustTarget + ")", "set RIVUS_RUST_TARGET=" + otherHost}, []string{same}},
		{"default target on its own machine", "extract", defaultRustTarget, defaultRustTarget, []string{"(" + defaultRustTarget + ")", same}, []string{"set RIVUS_RUST_TARGET="}},
		{"another target", "extract", "aarch64-pc-windows-msvc", otherHost, []string{"(aarch64-pc-windows-msvc)", "set RIVUS_RUST_TARGET=" + otherHost}, []string{same}},
		{"host target already", "extract", otherHost, otherHost, []string{"(" + otherHost + ")", same}, []string{"set RIVUS_RUST_TARGET="}},
		{"machine with no target", "extract", defaultRustTarget, "", []string{"set RIVUS_RUST_TARGET=<the target of this machine>"}, []string{same}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := rustFailureHint(tt.stage, tt.target, tt.host, cc)
			for _, w := range tt.has {
				if !strings.Contains(h, w) {
					t.Errorf("lacks %q: %s", w, h)
				}
			}
			for _, w := range tt.lacks {
				if strings.Contains(h, w) {
					t.Errorf("has %q: %s", w, h)
				}
			}
		})
	}
}

// A toolchain directory that is not named like the pinned toolchain is not sent to `rustup target add --toolchain <pinned>`; and a rust-std
// directory with nothing in it is not a rust-std.
func TestToolchainMessageByDirectoryName(t *testing.T) {
	pinned := fakeToolchain(t)
	linked := filepath.Join(t.TempDir(), "rustup", "toolchains", "mylink")
	if err := os.MkdirAll(filepath.Join(linked, "lib", "rustlib", defaultRustTarget, "lib"), 0o755); err != nil { // empty
		t.Fatal(err)
	}
	tests := []struct {
		name, tc string
		has      []string
		lacks    []string
	}{
		{"pinned name", pinned, []string{"rustup target add " + defaultRustTarget + " --toolchain " + pinnedToolchain}, []string{"is not named like"}},
		{"another name", linked, []string{"is not named like the pinned toolchain", "with the tool that made it"}, []string{"rustup target add " + defaultRustTarget + " --toolchain"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkToolchainTarget(tt.tc, defaultRustTarget)
			if err == nil {
				t.Fatal("no rust-std there: must be an error")
			}
			for _, w := range tt.has {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("lacks %q: %v", w, err)
				}
			}
			for _, w := range tt.lacks {
				if strings.Contains(err.Error(), w) {
					t.Errorf("has %q: %v", w, err)
				}
			}
		})
	}
	if rustupTargetAddCmd("rustup", linked, defaultRustTarget) != nil {
		t.Error("no command for a toolchain that is not the pinned one")
	}
}

func TestRustFailureHintCauses(t *testing.T) {
	tests := []struct {
		name, stage, stderr string
		has, lacks          string
	}{
		{"old proc-macro2", "extract", "error[E0635]: unknown feature `proc_macro_span_shrink`\n  --> proc-macro2-1.0.50/src/lib.rs", "cargo update -p proc-macro2", ""},
		{"old proc-macro2 by name only", "extract", "error: could not compile `proc-macro2`\nerror[E0635]: unknown feature", "cargo update -p proc-macro2", ""},
		{"E0635 of another crate", "extract", "error[E0635]: unknown feature `x` in foo", "", "proc-macro2"},
		{"lock does not fit", "fetch", "error: the lock file /p/Cargo.lock needs to be updated but --locked was passed\ncannot update the lock file /p/Cargo.lock because --locked was passed", "cargo update --workspace", ""},
		{"other fetch failure", "fetch", "error: failed to download", "", "rivus:"},
		{"lock sentence at extract", "extract", "cannot update the lock file because --locked was passed", "", "cargo update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := rustFailureHint(tt.stage, defaultRustTarget, otherHost, tt.stderr)
			if tt.has != "" && !strings.Contains(h, tt.has) {
				t.Errorf("lacks %q: %q", tt.has, h)
			}
			if tt.lacks != "" && strings.Contains(h, tt.lacks) {
				t.Errorf("has %q: %q", tt.lacks, h)
			}
		})
	}
}
