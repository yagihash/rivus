#!/usr/bin/env bash
# Checks scripts/taint-debt.sh on a small made-up tree (TAINT_DEBT_ROOT): the counts are right (files and lines apart for _test.go, functions, the
# ones over 100 and 200 lines, max* constants of both packages), the output is the same when run twice, and a special part with no file fails,
# and a loosen.json entry with an empty or missing file or lang fails and is named.
# The packages added later (internal/graphdb, cmd/rivus) are counted alone and in the sum of all, and a part may be a path or path#declaration
# (a missing file or a missing declaration fails).
# It also runs the script on the repository and checks that it succeeds (so the list of special parts matches the files). Usage: scripts/taint-debt_test.sh
source "$(dirname "$0")/ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/taint-debt-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
mkdir -p "$t/internal/taint" "$t/internal/valuecalls" "$t/internal/graphdb" "$t/cmd/rivus"
{
  printf 'package taint\n\nconst maxA = 1\n\nconst (\n\tmaxB = 2\n\tother = 3\n)\n\ntype s struct{}\n\nfunc (x *s) Big() {\n'
  for _ in $(seq 1 150); do echo '	_ = 1'; done
  printf '}\n\nfunc Huge() {\n'
  for _ in $(seq 1 250); do echo '	_ = 1'; done
  printf '}\n\nfunc small() {}\n'
} >"$t/internal/taint/a.go"
printf 'package taint\n\nfunc TestX() {}\n' >"$t/internal/taint/a_test.go"
printf 'package graphdb\n\nconst maxG = 1\n\nvar consumers = map[string]bool{}\n\nfunc G() {}\n' >"$t/internal/graphdb/syncstar.go"
printf 'package taint\n\nfunc runSitePath() {}\n' >"$t/internal/taint/runsite_path.go"
mkdir -p "$t/internal/runsite"
printf 'package runsite\n\ntype SyncStar struct{}\n' >"$t/internal/runsite/syncstar.go"
printf 'package main\n\nfunc H() {}\n' >"$t/cmd/rivus/h_test.go"
mkdir -p "$t/scripts/bench"
printf '[{"file":"programs/rust.json","lang":"rust"},{"file":"programs/rust.json","lang":"rust"},{"file":"axes/go.json","lang":"go"}]\n' >"$t/scripts/bench/loosen.json"
printf 'package valuecalls\n\nconst maxC = 1\n\nfunc F() {}\n' >"$t/internal/valuecalls/v.go"

out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a special part with no file in the made-up tree must fail"
case "$out" in *"MISSING"*) ;; *) die "the missing special part is not named: $out" ;; esac

# Only the list of special parts differs on the real repository; a tree that has every file makes the rest checkable.
for p in $(sed -n '/^special_parts=(/,/^)/p' scripts/taint-debt.sh | grep -v 'special_parts=\|^)\|"'); do
  printf 'package taint\n' >"$t/internal/taint/$p.go"
done
out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed on the made-up tree"
again=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>/dev/null)
[ "$out" = "$again" ] || die "two runs differ: the output is not deterministic"
# a whole-line match without a pipe or grep -q (grep -q closing its input early can end the writer with SIGPIPE under pipefail)
want() { case $'\n'"$out"$'\n' in *$'\n'"$1"$'\n'*) ;; *) die "missing line: '$1' in: $out" ;; esac; }
want "files (non-test): 22"
want "lines (non-test): 445"
want "special parts: 21"
want "package internal/graphdb:"
want "  files (non-test): 1"
want "  lines (non-test): 7"
want "package cmd/rivus:"
want "  files (test): 1"
want "  limit constants (max*): 1"
want "    maxG  internal/graphdb/syncstar.go:3"
want "all packages (internal/taint, internal/valuecalls, internal/graphdb, cmd/rivus):"
want "  files (non-test): 23"
want "  functions: 6"
want "  limit constants (max*): 4"
want "  internal/taint/runsite_path.go  (moves the hops of a Dart generator's call to the loop that runs it; the shape of a yield* hand-on)"
want "  internal/runsite/syncstar.go#SyncStar  (follows a Dart Iterable or Stream to the loops that run its body; Dart only)"
want "loosen.json entries (debt to pay back): 3"
want "    programs  2"
want "    axes  1"
want "    programs/rust.json  2"
want "    rust  2"
want "    go  1"
want "files (test): 1"
want "lines (test): 3"
want "functions: 5"
want "functions over 100 lines: 2"
want "functions over 200 lines: 1"
want "limit constants (max*): 3"
want "  maxA  internal/taint/a.go:3"
want "  maxB  internal/taint/a.go:6"
want "  maxC  internal/valuecalls/v.go:3"
want "   252  Huge  internal/taint/a.go"
# A declaration that is not in the file, and a file that is not there, fail and are named.
printf 'package runsite\n\nvar other = 1\n' >"$t/internal/runsite/syncstar.go"
out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a missing declaration must fail"
case "$out" in *"no declaration SyncStar in internal/runsite/syncstar.go"*) ;; *) die "the missing declaration is not named: $out" ;; esac
rm "$t/internal/taint/runsite_path.go"
out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a missing path file must fail"
case "$out" in *"no file internal/taint/runsite_path.go"*) ;; *) die "the missing file is not named: $out" ;; esac
for bad in '{"file":"axes/go.json","lang":""}' '{"file":"","lang":"go"}' '{"lang":"go"}'; do
  printf '[%s]\n' "$bad" >"$t/scripts/bench/loosen.json"
  out=$(TAINT_DEBT_ROOT=$t scripts/taint-debt.sh 2>&1) && die "a loosen.json entry $bad must fail"
  case "$out" in *"entry 0 has an empty file or lang"*) ;; *) die "the bad entry $bad is not named: $out" ;; esac
done
rm -rf "$t/internal"
real=$(scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed on the repository"
grep -qxF "loosen.json entries (debt to pay back): $(grep -c '"file"' scripts/bench/loosen.json)" <<<"$real" || die "loosen.json count on the repository is wrong"
scripts/taint-debt.sh >/dev/null 2>&1 || die "taint-debt.sh fails on the repository: the list of special parts does not match the files"
# CDPATH with a directory "scripts" in it: `cd scripts/..` would search it, print where it went and pick that directory as the root.
mkdir -p "$t/cdp/scripts/sub"
plain=$(scripts/taint-debt.sh 2>/dev/null)
cd_out=$(CDPATH=$t/cdp scripts/taint-debt.sh 2>/dev/null) || die "taint-debt.sh failed with CDPATH set"
[ "$plain" = "$cd_out" ] || die "with CDPATH set the output differs: $cd_out"
echo "taint-debt_test.sh: ok"
