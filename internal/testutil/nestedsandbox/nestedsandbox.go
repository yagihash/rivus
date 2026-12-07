// Package nestedsandbox lets the tests that start the sandbox of macOS (sandbox-exec) themselves be skipped where they already run under one.
//
// A process under seatbelt cannot apply another profile (sandbox-exec: sandbox_apply: Operation not permitted), so these tests always fail
// when `make check` runs inside such a sandbox (the one that a developer agent runs in). Whoever runs them there says so with
// RIVUS_TEST_NESTED_SANDBOX=1; nothing is found out by itself, so that a sandbox that breaks on the machine of a user is not skipped
// without a word. In CI (CI=true) the variable must not be set: there the tests run, on the macOS job.
package nestedsandbox

import (
	"os"
	"testing"
)

// Env is the variable that says that the tests run under seatbelt already.
const Env = "RIVUS_TEST_NESTED_SANDBOX"

// Skip skips t when RIVUS_TEST_NESTED_SANDBOX=1, and fails it when the variable is set in CI.
func Skip(t testing.TB) {
	t.Helper()
	v := os.Getenv(Env)
	if v != "" && os.Getenv("CI") == "true" {
		t.Fatalf("%s=%q is set in CI: the tests that start the sandbox must run there", Env, v)
		return
	}
	if v == "1" {
		t.Skipf("%s=1: a nested seatbelt cannot be started (sandbox_apply: Operation not permitted); the macOS job of CI checks it", Env)
	}
}
