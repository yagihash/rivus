#!/usr/bin/env bash
# Checks scripts/ci/loosen-check.sh in a temporary repository: which file of the base it compares with, also on a merge commit as CI checks out.
# Usage: scripts/ci/loosen-check_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/loosen-check-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
test_benchcmp "$t/benchcmp"
export BENCHCMP_BIN=$t/benchcmp PR_NUMBER=7
r=$t/repo
git init -q -b main "$r"
g() { git -C "$r" -c user.name=t -c user.email=t@t "$@"; }
mkdir -p "$r/scripts/ci" "$r/scripts/bench"
cp scripts/ci/lib.sh scripts/ci/loosen-check.sh "$r/scripts/ci/"
entry() { printf '[{"file":"flow/go.json","lang":"go","metric":"match","from":2,"to":1,"pr":%s,"reason":"approved"}]\n' "$1"; }
commit() { g add -A && g commit -q -m "$1"; }
run() { # <status wanted> <text wanted>
  local rc=0 out
  out=$(cd "$r" && bash scripts/ci/loosen-check.sh 2>&1) || rc=$?
  [ "$rc" = "$1" ] || die "loosen-check: status $rc, want $1 ($out)"
  case "$out" in *"$2"*) ;; *) die "loosen-check: '$out' lacks '$2'" ;; esac
}
entry 6 >"$r/scripts/bench/loosen.json"
commit base
export BASE_SHA=$(g rev-parse HEAD)
g checkout -q -b change
echo x >"$r/other"
commit other
run 0 "not changed by this pull request"
entry 7 >"$r/scripts/bench/loosen.json"
commit own
run 0 "all for this pull request"
entry 5 >"$r/scripts/bench/loosen.json"
commit another
run 1 "entry 1 is not for this pull request"
# main took in an entry after the pull request was made; the merge commit that CI checks out does not count it as the change's
g checkout -q main
entry 8 >"$r/scripts/bench/loosen.json"
commit main-moved
g checkout -q -b merged main
g merge -q --no-ff -m merge "$(g rev-parse change~2)"
run 0 "not changed by this pull request"
BASE_SHA='' run 1 "no BASE_SHA"
