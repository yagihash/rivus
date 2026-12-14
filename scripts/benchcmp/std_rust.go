package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// rustStdWorkspace copies the Rust std fixtures (stdlib/rust/<kind>/) into tmp/rust-std/stdlib/rust/<kind> and the runtime crate of the harness into
// tmp/rust-std/harness/rt/rust: the driver of a fixture names the runtime as ../../../harness/rt/rust/src/rt.rs, which is that place in the checkout too, but
// every fixture needs its Cargo.lock (rustLockfile; it is not in git, and a cargo that makes it while rivus reads the crate fails the run) and the checkout
// itself is not written. No line of a fixture changes: the ground truth names lines of fixture.rs.
func rustStdWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "rust-std")
	if err := copyTree(filepath.Join(bench, "harness", "rt", "rust"), filepath.Join(ws, "harness", "rt", "rust")); err != nil {
		return "", fmt.Errorf("%s: the runtime crate of the harness: %w", rustNotRun, err)
	}
	kinds, err := stdKinds(bench, "rust")
	if err != nil {
		return "", err
	}
	for _, k := range kinds {
		dir := filepath.Join(ws, "stdlib", "rust", k)
		if err := copyTree(filepath.Join(stdRoot(bench, "rust"), k), dir); err != nil {
			return "", err
		}
		if err := rustLockfile(dir); err != nil {
			return "", err
		}
	}
	logLockCacheStats(os.Stderr)
	return ws, nil
}

// rustStdLang: the crate of a kind is named after it (strings, format, encoding, errors), so the rules are those of a fixture of fixtures/rust.
func rustStdLang(ws string) Lang {
	return Lang{
		Name:  "rust",
		Title: "Rust",
		Rules: func(_, kind string) (string, error) {
			return render("rules", rustRulesTmpl, struct{ Crate string }{rustCrate(kind)})
		},
		Args: func(_, kind string) []string {
			args := []string{"-lang", "rust", "-C", filepath.Join(ws, "stdlib", "rust", kind)}
			if rustExtractor != "" {
				args = append(args, "-rust-extractor", rustExtractor)
			}
			return args
		},
		Check: func(bench string) error { return checkRust(bench, rustExtractor) },
	}
}
