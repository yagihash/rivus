#!/usr/bin/env bash
# Checks scripts/ci/release-pr.sh with a git repository made here and a fake `gh`: CHANGELOG.md only (passes), another file too (fails),
# the CI of the base failed (fails), the CI of the base not done within the limit (fails), done after a wait (passes).
# Usage: scripts/ci/release-pr_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/release-pr-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
g() { git -C "$t/repo" -c user.name=t -c user.email=t@example.invalid "$@"; }
git init -q "$t/repo"
echo x > "$t/repo/a.go"; echo x > "$t/repo/CHANGELOG.md"
g add -A; g commit -qm base; base=$(g rev-parse HEAD)
echo y >> "$t/repo/CHANGELOG.md"; g commit -qam changelog; only=$(g rev-parse HEAD)
echo y >> "$t/repo/a.go"; g commit -qam code; mixed=$(g rev-parse HEAD)
g checkout -q -b empty-branch "$base"; g commit -q --allow-empty -m empty; empty=$(g rev-parse HEAD)

# the fake gh: prints $t/gh-answers/N-th line (the last one repeats) for each call
mkdir "$t/bin"
cat > "$t/bin/gh" <<'GH'
#!/usr/bin/env bash
n=$(cat "$FAKE_DIR/count" 2>/dev/null || echo 0); n=$((n + 1)); echo "$n" > "$FAKE_DIR/count"
line=$(sed -n "${n}p" "$FAKE_DIR/answers"); [ -n "$line" ] || line=$(tail -n 1 "$FAKE_DIR/answers")
echo "$line"
GH
chmod +x "$t/bin/gh"
export FAKE_DIR="$t" PATH="$t/bin:$PATH" GITHUB_REPOSITORY=o/r RELEASE_PR_REPO_DIR="$t/repo" RELEASE_PR_POLL=1 RELEASE_PR_WAIT=3
run() { # <answers...> -- <base> <head>: 0 if the script passes
  local a=() ; while [ "$1" != -- ]; do a+=("$1"); shift; done; shift
  printf '%s\n' "${a[@]}" > "$t/answers"; rm -f "$t/count"
  bash scripts/ci/release-pr.sh "$@" >"$t/out" 2>&1
}
run "completed success" -- "$base" "$only" || { cat "$t/out"; die "CHANGELOG.md only did not pass"; }
grep -q 'files: 1' "$t/out" && grep -q "base commit: $base" "$t/out" && grep -q 'CI of the base commit: success' "$t/out" || die "the output does not say what was checked"
! run "completed success" -- "$base" "$mixed" || die "another file passed"
grep -q 'a.go' "$t/out" || die "the other file is not named"
! run "completed success" -- "$base" "$empty" || die "no file changed, and it passed"
grep -q 'files changed: 0' "$t/out" || die "no file changed, and the output does not say so"
! run "completed failure" -- "$base" "$only" || die "a failed CI of the base passed"
! run "none -" -- "$base" "$only" || die "a base without a run passed"
! run "in_progress -" -- "$base" "$only" || die "a CI that does not finish passed"
grep -q 'did not finish' "$t/out" || die "the wait is not reported"
run "in_progress -" "queued -" "completed success" -- "$base" "$only" || { cat "$t/out"; die "a CI that finished after a wait did not pass"; }
! run "completed success" -- "" "$only" || die "no base passed"
echo "release-pr_test: ok" >&2
