#!/usr/bin/env bash
# The job sandbox-linux. Usage: scripts/ci/sandbox-linux.sh <kernel|test|test-root>
# Environment: RIVUS_SBX_RED=1 (passed by the workflow).
# `test-root` runs the test binary under sudo (the only place that needs it); the secrets of the job are not in the environment of a job at all.
source "$(dirname "$0")/lib.sh"

case "${1:?usage: sandbox-linux.sh <kernel|test|test-root>}" in
  kernel)
    uname -r
    cat /sys/kernel/security/lsm || true ;;
  test)
    go_test_verbose -count=1 -timeout 20m -run 'TestSandbox' ./internal/sandbox ;;
  test-root)
    out=$(mktemp "$TMP_DIR/sandbox-root.XXXXXX")
    trap 'rm -f "$out"' EXIT
    go test -c -o "$TMP_DIR/sandbox.test" ./internal/sandbox
    cd internal/sandbox || exit 1
    sudo env "PATH=$PATH" "GOTOOLCHAIN=local" "RIVUS_SBX_RED=1" "GOCACHE=$TMP_DIR/gocache-root" "GOMODCACHE=$(go env GOMODCACHE)" \
      "$TMP_DIR/sandbox.test" -test.count=1 -test.v -test.run 'TestSandbox(ProbeEscapes|ClosesEveryWayOut|Baseline|AttrAsRoot)' 2>&1 | tee "$out"
    need_nonzero "tests that passed as root" "$(grep -cE '^--- PASS' "$out" || true)" ;;
  *) die "unknown step '$1'" ;;
esac
