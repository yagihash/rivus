#!/usr/bin/env bash
# Checks scripts/taint-debt.sh on a small made-up tree (TAINT_DEBT_ROOT): the counts are right (files and lines apart for _test.go, functions, the
# ones over 100 and 200 lines, max* constants of both packages), the output is the same when run twice, and a special part with no file fails,
# and a loosen.json entry with an empty or missing file or lang fails and is named.
# It also runs the script on the repository and checks that it succeeds (so the list of special parts matches the files). Usage: scripts/taint-debt_test.sh
source "$(dirname "$0")/ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/taint-debt-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir -p "$t/internal/taint" "$t/internal/valuecalls"
{
  printf 'package taint\n\nconst maxA = 1\n\nconst (\n\tmaxB = 2\n\tother = 3\n)\n\ntype s struct{}\n\nfunc (x *s) Big() {\n'
  for _ in $(seq 1 150); do echo '	_ = 1'; done
  printf '}\n\nfunc Huge() {\n'
  for _ in $(seq 1 250); do echo '	_ = 1'; done
  printf '}\n\nfunc small() {}\n'
} >"$t/internal/taint/a.go"
printf 'package taint\n\nfunc TestX() {}\n' >"$t/internal/taint/a_test.go"
mkdir -p "$t/scripts/bench"
printf '[{"file":"programs/rust.json","lang":"rust"},{"file":"programs/rust.json","lang":"rust"},{"file":"axes/go.json","lang":"go"}]\n' >"$t/scripts/bench/loosen.json"
printf 'package valuecalls\n\nconst maxC = 1\n\nfunc F() {}\n' >"$t/internal/valuecalls/v.go"

out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a special part with no file in the made-up tree must fail"
case "$out" in *"MISSING"*) ;; *) die "the missing special part is not named: $out" ;; esac

# Only the list of special parts differs on the real repository; a tree that has every file makes the rest checkable.
for p in $(sed -n '/^special_parts=(/,/^)/p' scripts/taint-debt.sh | grep -v 'special_parts=\|^)'); do
  printf 'package taint\n' >"$t/internal/taint/$p.go"
done
out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed on the made-up tree"
again=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>/dev/null)
[ "$out" = "$again" ] || die "two runs differ: the output is not deterministic"
want() { printf '%s\n' "$out" | grep -qxF -- "$1" || die "missing line: '$1' in: $out"; }
want "files (non-test): 21"
want "lines (non-test): 442"
want "special parts: 19"
want "loosen.json entries (debt to pay back): 3"
want "    programs  2"
want "    axes  1"
want "    programs/rust.json  2"
want "    rust  2"
want "    go  1"
want "files (test): 1"
want "lines (test): 3"
want "functions: 4"
want "functions over 100 lines: 2"
want "functions over 200 lines: 1"
want "limit constants (max*): 3"
want "  maxA  internal/taint/a.go:3"
want "  maxB  internal/taint/a.go:6"
want "  maxC  internal/valuecalls/v.go:3"
want "   252  Huge  internal/taint/a.go"
for bad in '{"file":"axes/go.json","lang":""}' '{"file":"","lang":"go"}' '{"lang":"go"}'; do
  printf '[%s]\n' "$bad" >"$t/scripts/bench/loosen.json"
  out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a loosen.json entry $bad must fail"
  case "$out" in *"entry 0 has an empty file or lang"*) ;; *) die "the bad entry $bad is not named: $out" ;; esac
done
rm -rf "$t/internal"
real=$(scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed on the repository"
printf '%s\n' "$real" | grep -qxF "loosen.json entries (debt to pay back): $(grep -c '"file"' scripts/bench/loosen.json)" || die "loosen.json count on the repository is wrong"
scripts/taint-debt.sh >/dev/null 2>&1 || die "taint-debt.sh fails on the repository: the list of special parts does not match the files"
# CDPATH with a directory "scripts" in it: `cd scripts/..` would search it, print where it went and pick that directory as the root.
mkdir -p "$t/cdp/scripts/sub"
plain=$(scripts/taint-debt.sh 2>/dev/null)
cd_out=$(CDPATH=$t/cdp scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed with CDPATH set"
[ "$plain" = "$cd_out" ] || die "with CDPATH set the output differs: $cd_out"
echo "taint-debt_test.sh: ok"
