#!/usr/bin/env bash
# Checks scripts/split-check.sh: two saves in a row are the same (the output is deterministic), compare of the same run says OK and how many
# inputs it ran, and compare fails (and says which file) when a saved file differs, when an input is missing, and when there is no saved dir.
# It also pins: a file that only the saved dir has (compare fails), a repository path with regular-expression characters (it is written as
# <root> and does not leak), and the first line of graph.txt (the parenthesis is closed, no time). scripts/ci/script-tests.sh runs it in CI.
# It runs the inputs several times, in parallel. Usage: scripts/split-check_test.sh
source "$(dirname "$0")/ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/split-check-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
export RIVUS=$t/rivus
go build -o "$RIVUS" ./cmd/rivus || die "go build failed"

# Every run of split-check.sh runs all the inputs (about 5 s), so the runs that do not depend on each other go in parallel, each with its own
# output files, and their results are checked after they all end.
scripts/split-check.sh save "$t/a" >"$t/save-a.out" 2>&1 &
pa=$!
scripts/split-check.sh save "$t/b" >"$t/save-b.out" 2>&1 &
pb=$!
wait $pa || { cat "$t/save-a.out" >&2; die "save failed"; }
wait $pb || { cat "$t/save-b.out" >&2; die "second save failed"; }
diff -r "$t/a" "$t/b" >"$t/diff.out" 2>&1 || { head -20 "$t/diff.out" >&2; die "two saves in a row differ: the output is not deterministic"; }
n=$(find "$t/a" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')
[ "$n" -ge 1 ] || die "save wrote no input"

# The saved dirs of the cases below are made before any run starts.
# changed: one finding less in the saved result.
cp -R "$t/a" "$t/changed"
first=$(find "$t/changed" -name findings.json | sort | sed -n 1p)
echo '[]' >"$first"
# ghost: a saved input that is not run now.
cp -R "$t/b" "$t/c"
cp -R "$t/c/$(ls "$t/c" | sed -n 1p)" "$t/c/ghost"
# extra: a file that only the saved dir has (the input itself is run now).
cp -R "$t/b" "$t/d"
f=$(find "$t/d" -name findings.json | sort | sed -n 1p)
cp "$f" "$(dirname "$f")/extra.json"

# A repository path with regular-expression characters: it is written as <root> (a fixed string), nothing of it is left.
r=$t/r.[1]*+/repo
mkdir -p "$r/testdata/ir"
cp -R testdata/go testdata/go-curated "$r/testdata/"
cp testdata/ir/dart_exceptions.jsonl testdata/ir/dart_exceptions_rules.yaml testdata/ir/dart_exceptions_rules.rules.yaml "$r/testdata/ir/"
# The outputs of the inputs hold no absolute path, so a wrapper adds one to `debug extract` (the neutral IR).
cat >"$t/rivus-abs" <<WRAP
#!/usr/bin/env bash
"$RIVUS" "\$@" || exit \$?
[ "\$1 \$2" = "debug extract" ] && echo '{"path":"'"\$RIVUS_SPLIT_CHECK_ROOT"'/x.go"}'
exit 0
WRAP
chmod +x "$t/rivus-abs"

scripts/split-check.sh compare "$t/a" >"$t/cmp-same.out" 2>&1 &
p_same=$!
scripts/split-check.sh compare "$t/changed" >"$t/cmp-changed.out" 2>&1 &
p_changed=$!
scripts/split-check.sh compare "$t/c" >"$t/cmp-ghost.out" 2>&1 &
p_ghost=$!
scripts/split-check.sh compare "$t/d" >"$t/cmp-extra.out" 2>&1 &
p_extra=$!
RIVUS=$t/rivus-abs RIVUS_SPLIT_CHECK_ROOT=$r scripts/split-check.sh save "$t/e" >"$t/save-e.out" 2>&1 &
p_e=$!
rc_same=0 rc_changed=0 rc_ghost=0 rc_extra=0 rc_e=0
wait $p_same || rc_same=$?
wait $p_changed || rc_changed=$?
wait $p_ghost || rc_ghost=$?
wait $p_extra || rc_extra=$?
wait $p_e || rc_e=$?

[ "$rc_same" = 0 ] || { cat "$t/cmp-same.out" >&2; die "compare of the same run failed"; }
grep -q "compared $n inputs" "$t/cmp-same.out" || die "compare does not say how many inputs it ran ($n)"
grep -q "split-check: OK" "$t/cmp-same.out" || die "compare does not say OK"

[ "$rc_changed" != 0 ] || die "compare passed with a changed findings.json"
grep -q "DIFFERENT .*/findings.json" "$t/cmp-changed.out" || die "compare did not say which file differs"

[ "$rc_ghost" != 0 ] || die "compare passed with a saved input that was not run"
! scripts/split-check.sh compare "$t/none" >"$t/cmp.out" 2>&1 || die "compare passed without a saved dir"

[ "$rc_extra" != 0 ] || die "compare passed with a file that only the saved dir has"
grep -q "DIFFERENT .*/extra.json" "$t/cmp-extra.out" || die "compare did not say which saved file is not written now"

# The first line of graph.txt: the counts in parentheses, closed, without the path and the time.
g=$(find "$t/a" -name graph.txt | sort | sed -n 1p)
line=$(head -1 "$g")
case "$line" in
  "rivus: wrote ("*" functions, "*" call sites, "*" edges, "*" sites, "*" files read)") ;;
  *) die "graph.txt first line has a wrong form: $line" ;;
esac
case "$line" in *" ms"*) die "graph.txt first line keeps the time: $line" ;; esac

[ "$rc_e" = 0 ] || { cat "$t/save-e.out" >&2; die "save with a special path failed"; }
! grep -rqF "$r" "$t/e" || die "the repository path is left in the saved output"
grep -rqF '"path":"<root>/x.go"' "$t/e" || die "the repository path is not written as <root>"
echo "split-check_test: ok" >&2
