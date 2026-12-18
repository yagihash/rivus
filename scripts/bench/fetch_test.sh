#!/usr/bin/env bash
# Checks scripts/bench/fetch.sh with a fake `git` (no network): a cache directory without .git is not taken for the checkout, even when git
# answers the wanted commit for it (as it does for a directory inside a work tree, where it asks the repository around), and a directory with
# .git at the wanted commit is kept. Usage: scripts/bench/fetch_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/fetch-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
want=$(grep -E '^[0-9a-f]{40}$' scripts/bench/rivus-bench.version)
mkdir "$t/bin"
cat > "$t/bin/git" <<'GIT'
#!/usr/bin/env bash
# `git -C <dir> <cmd>...`: rev-parse answers the wanted commit; init makes <dir>/.git; fetch fails; the rest does nothing.
dir=$2; cmd=$3
case "$cmd" in
  rev-parse) echo "$WANT" ;;
  init) mkdir -p "$dir/.git" ;;
  fetch) echo "fake: fetch failed" >&2; exit 1 ;;
esac
GIT
chmod +x "$t/bin/git"
export WANT=$want PATH="$t/bin:$PATH"
mkdir -p "$t/c1/rivus-bench"; echo keep > "$t/c1/rivus-bench/marker"
! BENCH_CACHE="$t/c1" scripts/bench/fetch.sh >"$t/out" 2>&1 || die "a directory without .git was taken for the checkout"
[ ! -e "$t/c1/rivus-bench/marker" ] || die "the directory without .git was kept"
mkdir -p "$t/c2/rivus-bench/.git"; echo keep > "$t/c2/rivus-bench/marker"
[ "$(BENCH_CACHE="$t/c2" scripts/bench/fetch.sh 2>/dev/null)" = "$t/c2/rivus-bench" ] || die "a checkout at the wanted commit was not used"
[ -e "$t/c2/rivus-bench/marker" ] || die "a checkout at the wanted commit was rebuilt"
# CDPATH with a directory "scripts" in it: the root found from the path of the script must stay the repository (the version file is read from it)
mkdir -p "$t/cdp/scripts/bench"
[ "$(CDPATH="$t/cdp" BENCH_CACHE="$t/c2" scripts/bench/fetch.sh 2>/dev/null)" = "$t/c2/rivus-bench" ] || die "with CDPATH set fetch.sh did not print the checkout alone"
echo "fetch_test: ok" >&2
