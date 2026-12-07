#!/usr/bin/env bash
# The tests of the scripts of scripts/ci (every scripts/ci/*_test.sh, scripts/split-check_test.sh, scripts/scalecmp/functime_test.sh and scripts/bench/rust-lockfiles_test.sh). Usage: scripts/ci/script-tests.sh
# Fails when one of them fails, and when none ran.
source "$(dirname "$0")/lib.sh"
n=0
for t in scripts/ci/*_test.sh scripts/split-check_test.sh scripts/scalecmp/functime_test.sh scripts/bench/dart-extractor_test.sh scripts/bench/rust-lockfiles_test.sh; do
  [ -e "$t" ] || continue
  log "$t"
  bash "$t"
  n=$((n + 1))
done
need_nonzero "script tests run" "$n"
