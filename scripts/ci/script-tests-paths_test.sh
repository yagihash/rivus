#!/usr/bin/env bash
# Checks which tests `scripts/ci/script-tests.sh guards` runs for the changed paths of a pull request (the table of scripts/ci/script-tests-paths.sh), and that the table is whole:
# every test has a row, every row is a test, and every file that the special parts of scripts/taint-debt.sh name is under a pattern of scripts/taint-debt_test.sh.
# Usage: scripts/ci/script-tests-paths_test.sh
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/script-tests-paths.sh"
t=$(mktemp -d "$TMP_DIR/script-tests-paths-test.XXXXXX")
trap 'rm -rf "$t"' EXIT

all=$(SCRIPT_TESTS_LIST=1 scripts/ci/script-tests.sh)
[ -n "$all" ] || die "no test listed"
# every test has a row
while IFS= read -r x; do
  script_test_paths "$x" >/dev/null || die "$x has no row in scripts/ci/script-tests-paths.sh"
done <<<"$all"
# every row is a test that exists and is run
for x in $(grep -oE 'scripts/[A-Za-z0-9/_.-]+_test\.sh' scripts/ci/script-tests-paths.sh | sort -u); do
  grep -qxF -- "$x" <<<"$all" || die "$x has a row but script-tests.sh does not run it"
done

# list <paths...>: the tests that `guards` runs for a pull request that changes these paths (an empty argument list is a list that could not be read)
list() {
  : >"$t/changed"
  [ $# -eq 0 ] || printf '%s\n' "$@" >"$t/changed"
  SCRIPT_TESTS_CHANGED=$t/changed SCRIPT_TESTS_LIST=1 scripts/ci/script-tests.sh guards 2>/dev/null
}
guards=$'scripts/ci/bench-langs-select_test.sh\nscripts/split-check_test.sh'
want() { # <name> <expected> <paths...>
  local name=$1 w=$2 got
  shift 2
  got=$(list "$@" | sort)
  [ "$got" = "$(sort <<<"$w")" ] || die "$name: got $(tr '\n' ' ' <<<"$got"), want $(tr '\n' ' ' <<<"$w")"
}
# nothing that a script test reads: the two guards, as before
want "a document" "$guards" README.md CHANGELOG.md skills/x/SKILL.md
want "an extractor" "$guards" extractor/dart/lib/a.dart
want "a test file" "$guards" internal/frontend/gossa/a_test.go
# the code a test reads
want "taint" "$guards"$'\nscripts/taint-debt_test.sh\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' internal/taint/a.go
want "valuecalls" "$guards"$'\nscripts/taint-debt_test.sh\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' internal/valuecalls/a.go
want "graphdb test file" "$guards" internal/graphdb/a_test.go
want "a doc.go and a README" "$guards" internal/model/doc.go internal/taint/README.md
want "cmd/rivus" "$guards"$'\nscripts/taint-debt_test.sh\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' cmd/rivus/main.go
want "runsite" "$guards"$'\nscripts/taint-debt_test.sh\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' internal/runsite/syncstar.go
want "another package" "$guards"$'\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' internal/model/a.go
want "go.mod" "$guards"$'\nscripts/taint-debt_test.sh\nscripts/ci/scale-watch_test.sh\nscripts/ci/measure_test.sh' go.mod
want "go-deps" "$guards"$'\nscripts/ci/bench-deps_test.sh' testdata/go-deps/gin/go.mod
want "other testdata" "$guards" testdata/go/a.go
# a list that could not be read runs every test
[ "$(list | sort)" = "$(sort <<<"$all")" ] || die "an empty list did not run every test"
# no argument runs every test, and a push to main has no `guards`
[ "$(SCRIPT_TESTS_LIST=1 scripts/ci/script-tests.sh | sort)" = "$(sort <<<"$all")" ] || die "no argument did not run every test"

# a pull request that changes what the other tests read runs all of them, not these rows (script_tests of bench-langs.sh)
st() { printf '%s\n' "$@" | scripts/ci/bench-langs.sh | sed -n 's/^script_tests=//p'; }
for p in scripts/ci/x.sh Makefile make/10-x.mk .github/workflows/ci.yml; do
  [ "$(st "$p")" = true ] || die "$p did not run every script test"
done
for p in internal/taint/a.go cmd/rivus/main.go testdata/go-deps/gin/go.mod README.md; do
  [ "$(st "$p")" = false ] || die "$p ran every script test: its rows are the table's"
done

# the special parts of taint-debt.sh: a file that one names is under a pattern of the test of taint-debt.sh, so that moving it is met in the pull request that does it
pats=$(script_test_paths scripts/taint-debt_test.sh)
files=$(sed -n '/^special_parts=(/,/^)/p' scripts/taint-debt.sh | grep -oE '(internal|cmd)/[A-Za-z0-9_/.-]+\.go' | sort -u)
[ -n "$files" ] || die "no file of a special part found in scripts/taint-debt.sh"
for f in $files; do
  printf '%s\n' "$f" >"$t/changed"
  script_test_selected scripts/taint-debt_test.sh "$t/changed" || die "$f is a special part of scripts/taint-debt.sh but is under no pattern of the row of taint-debt_test.sh ($pats)"
done
echo "script-tests-paths_test: ok" >&2
