#!/usr/bin/env bash
# The tests of the scripts of scripts/ci (every scripts/ci/*_test.sh, scripts/split-check_test.sh, scripts/scalecmp/functime_test.sh, scripts/bench/dart-extractor_test.sh, scripts/bench/rust-lockfiles_test.sh, scripts/bench/from-ci_test.sh and scripts/taint-debt_test.sh). Usage: scripts/ci/script-tests.sh [guards]
# `guards` is for a pull request that does not touch scripts/**, Makefile, make/** or .github/workflows/** (script_tests of bench-langs.sh): it runs the two tests that read the code of rivus itself
# (split-check_test.sh: the output of rivus is deterministic; bench-langs-select_test.sh: the narrowed packages are not imported by a wider one), and every test whose paths in script-tests-paths.sh
# the pull request changes (`git diff --name-only HEAD^1 HEAD`, as `changes` reads it; SCRIPT_TESTS_CHANGED=<file of paths> names them instead). When the paths cannot be read, every test runs.
# SCRIPT_TESTS_LIST=1 prints the tests that would run, one per line, and runs none.
# Fails when one of them fails, and when none ran.
# The tests run in parallel (SCRIPT_TESTS_JOBS at a time, the number of CPUs by default). Each makes its own directory with mktemp, so they do not
# share files. The output of each is kept apart and printed under its name when it ends, so that lines of two tests never mix.
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/script-tests-paths.sh"

jobs_max=${SCRIPT_TESTS_JOBS:-$( (nproc || sysctl -n hw.ncpu) 2>/dev/null || echo 2)}
case "$jobs_max" in '' | *[!0-9]* | 0) die "SCRIPT_TESTS_JOBS: '$jobs_max' is not a positive number" ;; esac

out=$(mktemp -d "$TMP_DIR/script-tests.XXXXXX")
trap 'rm -rf "$out"' EXIT

tests=()
for t in scripts/ci/*_test.sh scripts/split-check_test.sh scripts/scalecmp/functime_test.sh scripts/bench/dart-extractor_test.sh scripts/bench/rust-lockfiles_test.sh scripts/bench/from-ci_test.sh scripts/taint-debt_test.sh; do
  [ -e "$t" ] || continue
  tests+=("$t")
done
case "${1:-}" in
  '') ;;
  guards)
    changed=$out/changed
    if [ -n "${SCRIPT_TESTS_CHANGED:-}" ]; then cp "$SCRIPT_TESTS_CHANGED" "$changed"; else git diff --name-only HEAD^1 HEAD >"$changed" 2>/dev/null || : >"$changed"; fi
    # a list that could not be read is not "nothing changed": every test runs
    if [ -s "$changed" ]; then
      all=("${tests[@]}") tests=()
      for t in "${all[@]}"; do
        rc=0
        script_test_selected "$t" "$changed" || rc=$?
        case "$rc" in 0) tests+=("$t") ;; 1) ;; *) die "no row for $t" ;; esac
      done
    else
      log "guards: no changed path could be read: every test runs"
    fi ;;
  *) die "usage: scripts/ci/script-tests.sh [guards]" ;;
esac
if [ -n "${SCRIPT_TESTS_LIST:-}" ]; then printf '%s\n' "${tests[@]}"; exit 0; fi

# The tests of the bench scripts need the same benchcmp: build it once here and share it (test_benchcmp of lib.sh copies it).
if [ -z "${BENCHCMP_BIN:-}" ]; then
  go build -o "$out/benchcmp" ./scripts/benchcmp
  export BENCHCMP_BIN=$out/benchcmp
fi

# Each test writes its output to $out/<i>.log and its exit status to $out/<i>.rc.
run_one() { # run_one <i> <test>
  local rc=0 start=$SECONDS
  bash "$2" >"$out/$1.log" 2>&1 || rc=$?
  echo "$((SECONDS - start))" >"$out/$1.sec"
  echo "$rc" >"$out/$1.rc"
}

i=0
for t in "${tests[@]}"; do
  while [ "$(jobs -rp | wc -l)" -ge "$jobs_max" ]; do wait -n || true; done
  run_one "$i" "$t" &
  i=$((i + 1))
done
wait

n=0 failed=()
for i in "${!tests[@]}"; do
  t=${tests[$i]}
  rc=$(cat "$out/$i.rc" 2>/dev/null || echo missing)
  sec=$(cat "$out/$i.sec" 2>/dev/null || echo '?')
  echo "::group::$t (exit $rc, ${sec}s)" >&2
  cat "$out/$i.log" >&2 || true
  echo "::endgroup::" >&2
  if [ "$rc" = 0 ]; then n=$((n + 1)); else failed+=("$t"); log "FAILED: $t (exit $rc)"; fi
done
[ "${#failed[@]}" -eq 0 ] || die "${#failed[@]} script tests failed: ${failed[*]}"
need_nonzero "script tests run" "$n"
