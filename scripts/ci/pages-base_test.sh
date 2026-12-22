#!/usr/bin/env bash
# Checks scripts/ci/pages-base.sh with a git repository made here, and that the changes since the base it gives, judged by pages-paths.sh, still publish the code
# of a push whose CI run was skipped when the newer push has documents only.
# Usage: scripts/ci/pages-base_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/pages-base-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
script=$PWD/scripts/ci/pages-base.sh
paths=$PWD/scripts/ci/pages-paths.sh
g() { git -C "$t/repo" -c user.name=t -c user.email=t@example.invalid "$@"; }
git init -q "$t/repo"
mkdir "$t/repo/cmd"
echo x > "$t/repo/README.md"; g add -A; g commit -qm published; published=$(g rev-parse HEAD)
echo x > "$t/repo/cmd/a.go"; g add -A; g commit -qm code
echo y >> "$t/repo/README.md"; g commit -qam docs; head=$(g rev-parse HEAD)
base() { (cd "$t/repo" && GIT_DIR="$t/repo/.git" bash "$script" "$1"); }

[ "$(base "$published")" = "$published" ] || die "the last published commit is not the base"
[ "$(base "${published:0:8}")" = "$published" ] || die "a short hash is not the base"
g diff --name-only "$(base "$published")" HEAD | bash "$paths" || die "the code since the published commit is not published"
for last in "" "$head" "not-a-hash" 0123456789abcdef; do
  [ "$(base "$last")" = 'HEAD^' ] || die "'$last' did not give HEAD^"
done
g checkout -q "$published"
[ "$(base "$head")" = 'HEAD^' ] || die "a commit ahead of HEAD did not give HEAD^"
echo "pages-base_test: ok" >&2
