#!/usr/bin/env bash
# Checks scripts/split-check.sh: two saves in a row are the same (the output is deterministic), compare of the same run says OK and how many
# inputs it ran, and compare fails (and says which file) when a saved file differs, when an input is missing, and when there is no saved dir.
# It also pins: a file that only the saved dir has (compare fails), a repository path with regular-expression characters (it is written as
# <root> and does not leak), and the first line of graph.txt (the parenthesis is closed, no time). scripts/ci/script-tests.sh runs it in CI.
# It runs the inputs several times (about a minute). Usage: scripts/split-check_test.sh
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

# A file that only the saved dir has (the input itself is run now).
cp -R "$t/b" "$t/d"
f=$(find "$t/d" -name findings.json | sort | head -1)
cp "$f" "$(dirname "$f")/extra.json"
! scripts/split-check.sh compare "$t/d" >"$t/cmp.out" 2>&1 || die "compare passed with a file that only the saved dir has"
grep -q "DIFFERENT .*/extra.json" "$t/cmp.out" || die "compare did not say which saved file is not written now"

# The first line of graph.txt: the counts in parentheses, closed, without the path and the time.
g=$(find "$t/a" -name graph.txt | sort | head -1)
line=$(head -1 "$g")
case "$line" in
  "rivus: wrote ("*" functions, "*" call sites, "*" edges, "*" sites, "*" files read)") ;;
  *) die "graph.txt first line has a wrong form: $line" ;;
esac
case "$line" in *" ms"*) die "graph.txt first line keeps the time: $line" ;; esac

# A repository path with regular-expression characters: it is written as <root> (a fixed string), nothing of it is left.
r=$t/r.[1]*+/repo
mkdir -p "$r/testdata/ir"
cp -R testdata/go testdata/go-curated "$r/testdata/"
cp testdata/ir/dart_exceptions.jsonl testdata/ir/dart_exceptions_rules.yaml "$r/testdata/ir/"
# The outputs of the inputs hold no absolute path, so a wrapper adds one to `debug extract` (the neutral IR).
cat >"$t/rivus-abs" <<WRAP
#!/usr/bin/env bash
"$RIVUS" "\$@" || exit \$?
[ "\$1 \$2" = "debug extract" ] && echo '{"path":"'"\$RIVUS_SPLIT_CHECK_ROOT"'/x.go"}'
exit 0
WRAP
chmod +x "$t/rivus-abs"
RIVUS=$t/rivus-abs RIVUS_SPLIT_CHECK_ROOT=$r scripts/split-check.sh save "$t/e" >"$t/save-e.out" 2>&1 || { cat "$t/save-e.out" >&2; die "save with a special path failed"; }
! grep -rqF "$r" "$t/e" || die "the repository path is left in the saved output"
grep -rqF '"path":"<root>/x.go"' "$t/e" || die "the repository path is not written as <root>"
echo "split-check_test: ok" >&2
