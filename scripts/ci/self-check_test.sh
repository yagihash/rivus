#!/usr/bin/env bash
# Tests scripts/ci/self-check.sh: the judgement of the self-analysis against the base (warn, fail, per function, approval, limit, no base). Usage: scripts/ci/self-check_test.sh
source "$(dirname "$0")/lib.sh"
d=$(mktemp -d "$TMP_DIR/self-check-test.XXXXXX")
trap 'rm -rf "$d"' EXIT
mk() { printf '{"summary_elems": %s, "functions": %s, "passes": 5, "seconds": 80}\n' "$2" "$3" >"$d/$1.json"; }
mkdir "$d/approved"
echo '{"pr": 7, "max_elems": 150000, "reason": "x"}' >"$d/approved/7.json"
echo '{"pr": 7, "max_elems": 150000, "reason": "x"}' >"$d/approved/9.json"
n=0
# want <exit status> <text in the output or ''> <label> <env...> -- <args...>
want() {
  local code=$1 text=$2 label=$3 out rc=0
  shift 3
  out=$(env SELF_APPROVED_DIR="$d/approved" "$@" 2>&1) || rc=$?
  [ "$rc" -eq "$code" ] || die "$label: exit $rc, want $code: $out"
  case "$out" in *"$text"*) ;; *) die "$label: no '$text' in: $out" ;; esac
  n=$((n + 1))
}
S=scripts/ci/self-check.sh
mk base 100000 4000
mk same 102000 4000
out=$($S "$d/same.json" "$d/base.json"); case "$out" in *WARN*) die "2% warned" ;; esac; n=$((n + 1))
mk warn 108000 4000;   want 0 "WARN" "+8% warns" $S "$d/warn.json" "$d/base.json"
mk big 120000 4000;    want 1 "FAIL" "+20% fails" PR_NUMBER=1 $S "$d/big.json" "$d/base.json"
mk code 120000 4800;   want 0 "関数あたりは増えていない" "+20% with the same per function passes" $S "$d/code.json" "$d/base.json"
mk appr 120000 4000;   want 0 "承認がある" "approved pr passes" PR_NUMBER=7 $S "$d/appr.json" "$d/base.json"
want 1 "FAIL" "an approval of another pr does not count" PR_NUMBER=8 $S "$d/appr.json" "$d/base.json"
want 1 "無効" "a file whose pr differs from its name is invalid" PR_NUMBER=9 $S "$d/appr.json" "$d/base.json"
want 1 "FAIL" "no directory means no approval" PR_NUMBER=7 SELF_APPROVED_DIR="$d/none" $S "$d/appr.json" "$d/base.json"
mk over 200000 4000;   want 1 "上限" "over the limit fails without a base" $S "$d/over.json"
mk fine 150000 4000;   want 0 "base なし" "no base: only the limit" $S "$d/fine.json" "$d/missing.json"
want 1 "上限" "the limit is not approvable" PR_NUMBER=7 SELF_MAX_ELEMS=100000 $S "$d/appr.json" "$d/base.json"
echo "self-check_test: $n cases passed"
