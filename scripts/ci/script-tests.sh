#!/usr/bin/env bash
# The tests of the scripts of scripts/ci (every scripts/ci/*_test.sh). Usage: scripts/ci/script-tests.sh
# Fails when one of them fails, and when none ran.
source "$(dirname "$0")/lib.sh"
n=0
for t in scripts/ci/*_test.sh; do
  [ -e "$t" ] || continue
  log "$t"
  bash "$t"
  n=$((n + 1))
done
need_nonzero "script tests run" "$n"
