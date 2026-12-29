#!/usr/bin/env bash
# The job sandbox (macOS). Usage: scripts/ci/sandbox.sh
# Environment: RIVUS_SBX_RED=1 (passed by the workflow).
source "$(dirname "$0")/lib.sh"
# RIVUS_TEST_NESTED_SANDBOX=1 skips the tests that start sandbox-exec (where they run under seatbelt already, as a developer agent does): it must
# not reach this job (the tests fail on it too: internal/testutil/nestedsandbox)
[ -z "${RIVUS_TEST_NESTED_SANDBOX:-}" ] || die "RIVUS_TEST_NESTED_SANDBOX=$RIVUS_TEST_NESTED_SANDBOX is set: the tests of the sandbox would be skipped"
go_test_verbose -count=1 -timeout 20m -run 'TestSandbox(Stops|Closes|Time|Output|Environment|Unavailable|Stderr|Program)' ./internal/sandbox
# the removal of a tree rests on what the kernel of macOS does with a name (the other jobs run it on Linux only)
go_test_verbose -count=1 -timeout 5m -run '^Test(RemoveTree|ChmodDir)' ./internal/lastguard
# the tests of cmd/rivus that start sandbox-exec themselves (skipped with RIVUS_TEST_NESTED_SANDBOX=1): each must pass, not be skipped
out=$(mktemp "$TMP_DIR/gotest.XXXXXX")
go test -v -count=1 -timeout 20m -run '^(TestSandboxChildStderrHasNoControlCharacter|TestIndexWithoutRustIsNotExhaustive)$' ./cmd/rivus 2>&1 | tee "$out"
for t in TestSandboxChildStderrHasNoControlCharacter TestIndexWithoutRustIsNotExhaustive; do
  grep -qE "^--- PASS: $t " "$out" || die "$t did not pass (skipped or not run)"
done
rm -f "$out"
