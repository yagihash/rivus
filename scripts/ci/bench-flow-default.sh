#!/usr/bin/env bash
# The job bench-flow-default. Usage: scripts/ci/bench-flow-default.sh [output directory (default: bench-out/default)]
# It measures the flow of values with the default flags (`BENCH_FLOW_FLAGS=default make bench-flow`: without -numeric-taint, and only the rows of type string; the
# int rows are out of scope, see scripts/benchcmp/README.md) and writes rows.tsv and summary.md into the output directory. It is a job of its own so that
# scripts/ci/bench-flow.sh keeps its time (pages.yml runs both on a push to main and builds the site from bench-out, which holds bench-out/default).
# The numbers are a ratchet (scripts/bench/baseline-default.json, `benchcmp ratchet`), checked as the one of bench-flow.sh is: a worse or a better count fails; in a
# pull request ($BASE_SHA is set) the baseline must not be worse than the base's (skipped when the base has no such file), a warning only for a change of the
# definition of the bench (scripts/ci/bench-base-mode.sh). A measurement that classified no row, or none of a language, fails too.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/default}
rm -rf "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
work=$(mktemp -d "$TMP_DIR/bench-flow-default.XXXXXX")
trap 'rm -rf "$work"' EXIT
BENCH_FLOW_FLAGS=default make bench-flow BENCH_OUT="$out"
need_nonzero "rows classified (default flags)" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "rows classified (default flags, $l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
done
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"

# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
ratchet_status=0
ratchet_out=$("$benchcmp" ratchet -rows "$out/rows.tsv" -baseline scripts/bench/baseline-default.json 2>&1) || ratchet_status=$?
printf '%s\n' "$ratchet_out" | tee -a "$out/summary.md" >&2

base_status=0
if [ -z "${BASE_SHA:-}" ]; then
  base_out="benchcmp ratchet -base (default flags): skipped (no BASE_SHA: not a pull request)"
else
  base_file=$work/base-baseline-default.json
  if git fetch --quiet --depth=1 origin "$BASE_SHA" && git cat-file -e "$BASE_SHA:scripts/bench/baseline-default.json" 2>/dev/null; then
    git show "$BASE_SHA:scripts/bench/baseline-default.json" >"$base_file"
    mode=fail
    changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || {
      git fetch --quiet --deepen=500 origin "$(git rev-parse HEAD)" "$BASE_SHA" 2>/dev/null || true
      changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || changed=""
    }
    if [ -n "$changed" ]; then mode=$(printf '%s\n' "$changed" | scripts/ci/bench-base-mode.sh); fi
    warn_args=()
    if [ "$mode" = warn ]; then warn_args=(-warn -rows "$out/rows.tsv"); fi
    base_out=$("$benchcmp" ratchet -base "$base_file" -baseline scripts/bench/baseline-default.json ${warn_args[@]+"${warn_args[@]}"} 2>&1) || base_status=$?
  elif git cat-file -e "$BASE_SHA" 2>/dev/null; then
    base_out="benchcmp ratchet -base (default flags): skipped (the base commit has no scripts/bench/baseline-default.json)"
  else
    base_out="benchcmp ratchet -base (default flags): FAIL (could not get the base commit $BASE_SHA)"
    base_status=1
  fi
fi
printf '%s\n' "$base_out" | tee -a "$out/summary.md" >&2
[ "$ratchet_status" -ne 0 ] && exit "$ratchet_status"
exit "$base_status"
