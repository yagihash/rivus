#!/usr/bin/env bash
# Shared by scripts/ci/*.sh (sourced, not run). The scripts are what the jobs of .github/workflows/ci.yml run; the workflow keeps the triggers,
# the permissions, the actions, the caches and the conditions, and nothing else. No script is given a secret.
#
# Rule: a script that passes has run something. The helpers below count what ran (packages that ran a test, tests that passed, directories
# that were prepared) and fail when the count is 0, so that a wrong filter or a renamed test cannot turn a job green by running nothing.
set -euo pipefail

# Every script runs from the root of the repository, whatever the directory it was called from.
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$ROOT"

# The temporary directory of the runner (RUNNER_TEMP), or one that this machine gives.
TMP_DIR=${RUNNER_TEMP:-${TMPDIR:-/tmp}}

log() { echo "== $*" >&2; }
die() { echo "error: $*" >&2; exit 1; }

# need_nonzero <what> <count>: fail unless <count> is a number greater than 0.
need_nonzero() {
  local what=$1 n=${2:-0}
  case "$n" in
    '' | *[!0-9]*) die "$what: the count '$n' is not a number" ;;
  esac
  [ "$n" -gt 0 ] || die "$what: 0 — nothing ran, so this is not a pass"
  echo "$what: $n" >&2
}

# go_test_pkgs <go test args...>: run `go test` (without -v) and require at least one package that ran a test
# ("ok" lines that are not "[no tests to run]").
go_test_pkgs() {
  local out n
  out=$(mktemp "$TMP_DIR/gotest.XXXXXX")
  go test "$@" 2>&1 | tee "$out"   # pipefail: a failed go test fails the script
  n=$(grep -E '^ok[[:space:]]' "$out" | grep -vc 'no tests to run' || true)
  rm -f "$out"
  need_nonzero "packages that ran tests" "$n"
}

# go_test_verbose <go test args...>: run `go test -v` (for a -run filter) and require at least one top-level test that passed.
go_test_verbose() {
  local out n
  out=$(mktemp "$TMP_DIR/gotest.XXXXXX")
  go test -v "$@" 2>&1 | tee "$out"
  n=$(grep -cE '^--- PASS' "$out" || true)
  rm -f "$out"
  need_nonzero "tests that passed" "$n"
}
