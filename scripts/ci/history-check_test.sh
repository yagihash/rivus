#!/usr/bin/env bash
# Checks scripts/ci/history-check.sh: the parent is in the history (no warning), is not (a warning, and it passes), a parent of zeros (no check).
# Usage: scripts/ci/history-check_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/history-check-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
printf '{"rivus":"aaaa1111","total":{}}\n{"rivus":"bbbb2222","total":{}}\n' > "$t/h.jsonl"
out=$(scripts/ci/history-check.sh "$t/h.jsonl" bbbb2222 2>&1) || die "a parent in the history failed"
case "$out" in *::warning::*) die "a warning for a parent in the history" ;; esac
out=$(scripts/ci/history-check.sh "$t/h.jsonl" cccc3333 2>&1) || die "a parent not in the history failed"
case "$out" in *::warning::*) ;; *) die "no warning for a parent not in the history" ;; esac
: > "$t/empty.jsonl"
out=$(scripts/ci/history-check.sh "$t/empty.jsonl" cccc3333 2>&1) || die "an empty history failed"
case "$out" in *::warning::*) ;; *) die "no warning for an empty history" ;; esac
out=$(scripts/ci/history-check.sh "$t/h.jsonl" 0000000000000000000000000000000000000000 2>&1) || die "a parent of zeros failed"
case "$out" in *::warning::*) die "a warning for a parent of zeros" ;; esac
! scripts/ci/history-check.sh "$t/h.jsonl" 'x y' >/dev/null 2>&1 || die "a bad commit passed"
echo "history-check_test: ok" >&2
