#!/usr/bin/env bash
# Which paths of a pull request make which tests of scripts/ci/script-tests.sh run. Sourced by script-tests.sh and by script-tests-paths_test.sh.
#
# A pull request that changes scripts/**, Makefile, make/** or .github/workflows/** runs every test (script_tests of bench-langs.sh); a push to main runs every test. Any other pull
# request runs the tests below whose patterns match one of its changed paths, and nothing else (`script-tests.sh guards`). So a row lists only the paths OUTSIDE those four that can
# change the result of the test: what it builds, runs or reads of the repository itself. A test that is not in the table is an error (a new test has to say what it reads).
# The rows were found by running every test on a copy of the repository without cmd, testdata, extractor, skills, docs, the documents and all of internal but graphcheck: the tests that
# failed there are the ones with a pattern.
#
# script_test_paths <test>: the patterns (bash globs, a `*` also matches `/`; one that starts with `!` leaves out the paths it matches: a test file does not change the rivus that is built) on one line; empty for a test that reads nothing outside the four; fails for a test with no row.
script_test_paths() {
  case "$1" in
    # The guards: they build rivus and run it on testdata (split-check), and read the imports of every package (bench-langs-select). They run in every pull request.
    scripts/split-check_test.sh | scripts/ci/bench-langs-select_test.sh) echo '*' ;;
    # The list of special parts of scripts/taint-debt.sh counts the code of these packages, and names declarations in files of them (a part moved or deleted fails the script); `go run` needs go.mod.
    # scripts/taint-debt_test.sh checks that every file the list names is matched here.
    scripts/taint-debt_test.sh) echo '!*_test.go !*/README.md !*/doc.go internal/taint/* internal/valuecalls/* internal/graphdb/* internal/runsite/* cmd/rivus/* go.mod go.sum' ;;
    # It builds the real rivus (`go build ./cmd/rivus`) and measures the work it does on generated shapes (internal/testutil/goscalegen): any code of rivus changes the counts.
    scripts/ci/scale-watch_test.sh | scripts/ci/measure_test.sh) echo '!*_test.go !*/testdata/* !*/README.md !*/doc.go cmd/* internal/* go.mod go.sum' ;;
    # It loops over the directories of testdata/go-deps (each is a module that the script downloads and runs rivus on).
    scripts/ci/bench-deps_test.sh) echo 'testdata/go-deps/*' ;;
    # It reads the file names of internal/sandbox and .github/actions, which the filters of ci.yml have to cover.
    scripts/ci/ci-paths_test.sh) echo 'internal/sandbox/* .github/actions/*' ;;
    # Everything else works on the files of scripts/, Makefile, make/ and .github/workflows/, on fakes, or in a repository the test makes itself.
    # (dart-extractor_test.sh only needs the directory extractor/dart to exist; the benchcmp that most of them build is built before any test runs, so a build that fails fails the step.)
    scripts/ci/bench-axes_test.sh | scripts/ci/bench-base-mode_test.sh | scripts/ci/bench-calls_test.sh | scripts/ci/bench-ci-ok_test.sh | scripts/ci/bench-codegen_test.sh | \
      scripts/ci/bench-combos_test.sh | scripts/ci/bench-flow_test.sh | scripts/ci/bench-from-ci_test.sh | scripts/ci/bench-job_test.sh | scripts/ci/bench-langs_test.sh | \
      scripts/ci/bench-programs_test.sh | scripts/ci/bench-ratchet-base_test.sh | scripts/ci/bench-reasons_test.sh | scripts/ci/bench-small_test.sh | scripts/ci/bench-std_test.sh | scripts/ci/comment-leak_test.sh | \
      scripts/ci/dev-setup-pins_test.sh | scripts/ci/history-check_test.sh | scripts/ci/lib-root_test.sh | scripts/ci/loosen-check_test.sh | scripts/ci/pages-artifacts_test.sh | scripts/ci/pages-build_test.sh | \
      scripts/ci/pages-merge_test.sh | scripts/ci/pages-order_test.sh | scripts/ci/pages-paths_test.sh | scripts/ci/pipefail-head_test.sh | scripts/ci/release-pr_test.sh | \
      scripts/ci/script-tests-paths_test.sh | scripts/ci/self-check_test.sh | scripts/ci/test_test.sh | scripts/scalecmp/functime_test.sh | scripts/bench/dart-extractor_test.sh | \
      scripts/bench/rust-lockfiles_test.sh | scripts/bench/from-ci_test.sh | \
      scripts/ci/push-base_test.sh | scripts/ci/pages-base_test.sh | scripts/ci/go-test-timed_test.sh) echo '' ;;
    *) return 1 ;;
  esac
}

# script_test_selected <test> <file of changed paths, one per line>: 0 when one of the paths matches a pattern of the test.
script_test_selected() {
  local pats p pat hit out
  pats=$(script_test_paths "$1") || { echo "script-tests-paths: $1 has no row in script_test_paths (scripts/ci/script-tests-paths.sh)" >&2; return 2; }
  [ -n "$pats" ] || return 1
  set -f
  while IFS= read -r p || [ -n "$p" ]; do
    hit=0 out=0
    for pat in $pats; do
      # shellcheck disable=SC2053
      case "$pat" in
        '!'*) if [[ $p == ${pat#!} ]]; then out=1; fi ;;
        *) if [[ $p == $pat ]]; then hit=1; fi ;;
      esac
    done
    if [ "$hit" = 1 ] && [ "$out" = 0 ]; then set +f; return 0; fi
  done <"$2"
  set +f
  return 1
}
