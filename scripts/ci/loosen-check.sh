#!/usr/bin/env bash
# A pull request that changes scripts/bench/loosen.json must not keep the entries of other pull requests (`benchcmp loosen-check`): this gives it the
# file as the base commit has it. The checkout needs the base commit (fetch-depth: 0). Usage: BASE_SHA=... PR_NUMBER=... scripts/ci/loosen-check.sh
source "$(dirname "$0")/lib.sh"

[ -n "${BASE_SHA:-}" ] || die "loosen-check: no BASE_SHA: it judges a pull request only"
work=$(mktemp -d "$TMP_DIR/loosen-check.XXXXXX")
trap 'rm -rf "$work"' EXIT
sha=$(bench_base_sha)
git cat-file -e "$sha^{commit}" || die "loosen-check: the base commit $sha is not in the checkout"
rc=0
bench_extract_baseline "$sha" scripts/bench/loosen.json "$work/base.json" || rc=$?
case "$rc" in
  0) base=$work/base.json ;;
  2) base='' ;;
  *) die "loosen-check: could not read scripts/bench/loosen.json of $sha" ;;
esac
benchcmp=${BENCHCMP_BIN:-}
if [ -z "$benchcmp" ]; then
  benchcmp=$work/benchcmp
  go build -o "$benchcmp" ./scripts/benchcmp
fi
"$benchcmp" loosen-check -base "$base"
