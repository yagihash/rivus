#!/usr/bin/env bash
# Checks scripts/ci/push-base.sh with a git repository made here and a fake `gh`: the latest successful run that is an earlier commit of HEAD is the base
# (runs of HEAD and of commits that are not behind it are passed over), none gives an empty base, and an API that fails fails the script.
# Usage: scripts/ci/push-base_test.sh
source "$(dirname "$0")/lib.sh"
t=$(mktemp -d "$TMP_DIR/push-base-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
script=$PWD/scripts/ci/push-base.sh
g() { git -C "$t/repo" -c user.name=t -c user.email=t@example.invalid "$@"; }
git init -q "$t/repo"
g commit -q --allow-empty -m a; a=$(g rev-parse HEAD)
g commit -q --allow-empty -m b; b=$(g rev-parse HEAD)
g commit -q --allow-empty -m c; c=$(g rev-parse HEAD)
g checkout -q -b side "$a"; g commit -q --allow-empty -m side; side=$(g rev-parse HEAD)
g checkout -q "$c"
mkdir "$t/bin"
cat > "$t/bin/gh" <<'GH'
#!/usr/bin/env bash
[ -f "$FAKE_DIR/runs" ] || exit 1
cat "$FAKE_DIR/runs"
GH
chmod +x "$t/bin/gh"
export FAKE_DIR="$t" PATH="$t/bin:$PATH" GITHUB_REPOSITORY=o/r
# the script reads the repository of the directory it runs in
run() { (cd "$t/repo" && GIT_DIR="$t/repo/.git" bash "$script" 2>/dev/null); }
runs() { printf '%s\n' "$@" > "$t/runs"; }

runs "$c" "$side" "$b" "$a"
got=$(run); [ "$got" = "base=$b" ] || die "want base=$b, got $got"
runs "$a"
got=$(run); [ "$got" = "base=$a" ] || die "a run further back is not the base: $got"
runs "$side"
got=$(run); [ "$got" = "base=" ] || die "no earlier run: want an empty base, got $got"
rm "$t/runs"
! run >/dev/null || die "an API that fails did not fail the script"
echo "push-base_test: ok" >&2
