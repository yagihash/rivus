#!/usr/bin/env bash
# Checks scripts/split-check.sh: two saves in a row are the same (the output is deterministic), compare of the same run says OK and how many
# inputs it ran, and compare fails (and says which file) when a saved file differs, when an input is missing, and when there is no saved dir.
# It runs the inputs three times (about a minute). Usage: scripts/split-check_test.sh
source "$(dirname "$0")/ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/split-check-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
export RIVUS=$t/rivus
go build -o "$RIVUS" ./cmd/rivus || die "go build failed"

scripts/split-check.sh save "$t/a" >"$t/save-a.out" 2>&1 || { cat "$t/save-a.out" >&2; die "save failed"; }
scripts/split-check.sh save "$t/b" >"$t/save-b.out" 2>&1 || { cat "$t/save-b.out" >&2; die "second save failed"; }
diff -r "$t/a" "$t/b" >"$t/diff.out" 2>&1 || { head -20 "$t/diff.out" >&2; die "two saves in a row differ: the output is not deterministic"; }
n=$(find "$t/a" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')
[ "$n" -ge 1 ] || die "save wrote no input"

scripts/split-check.sh compare "$t/a" >"$t/cmp.out" 2>&1 || { cat "$t/cmp.out" >&2; die "compare of the same run failed"; }
grep -q "compared $n inputs" "$t/cmp.out" || die "compare does not say how many inputs it ran ($n)"
grep -q "split-check: OK" "$t/cmp.out" || die "compare does not say OK"

# A changed output: one finding less in the saved result.
first=$(find "$t/a" -name findings.json | sort | head -1)
echo '[]' >"$first"
! scripts/split-check.sh compare "$t/a" >"$t/cmp.out" 2>&1 || die "compare passed with a changed findings.json"
grep -q "DIFFERENT .*/findings.json" "$t/cmp.out" || die "compare did not say which file differs"

# A saved input that is not run now, and no saved dir.
cp -R "$t/b" "$t/c"
cp -R "$t/c/$(ls "$t/c" | head -1)" "$t/c/ghost"
! scripts/split-check.sh compare "$t/c" >"$t/cmp.out" 2>&1 || die "compare passed with a saved input that was not run"
! scripts/split-check.sh compare "$t/none" >"$t/cmp.out" 2>&1 || die "compare passed without a saved dir"
echo "split-check_test: ok" >&2
