#!/usr/bin/env bash
# The measurement of the calls in CI. Usage: scripts/ci/bench-calls.sh [output directory (default: bench-out)]
# bench-flow.sh calls it after the flow of values, with the same output directory (it is not a job of its own: ci.yml and pages.yml run bench-flow.sh, so
# neither workflow changes). It runs `make bench-calls` (scripts/bench/calls.sh) and writes calls.tsv, calls.json and calls-summary.md into the directory.
# It fails when no row was classified (in all, and in each language of BENCH_LANGS), when a row has a class that this script does not know (a row that is not
# classified), and when the counts of calls.json do not agree with the rows of calls.tsv. There is no ratchet: the numbers are only shown (Pages).
# BENCH_CALLS_REPEAT=1 runs the measurement a second time and fails unless calls.tsv and calls.json are the same bytes (the check that it is deterministic).
# No secret is given to it.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
command -v jq >/dev/null || die "jq is needed"
mkdir -p "$out"
make bench-calls BENCH_OUT="$out"

# the classes of benchcmp (scripts/benchcmp/calls_classify.go); the 6th column of calls.tsv
classes='edge uncertain silent_miss implicit_edge implicit_no_edge extra extra_unprobed'
check_rows() {
  local dir=$1 tsv=$1/calls.tsv
  [ -s "$tsv" ] || die "$tsv is missing or empty"
  [ -s "$dir/calls.json" ] || die "$dir/calls.json is missing or empty"
  [ -s "$dir/calls-summary.md" ] || die "$dir/calls-summary.md is empty"
  # a row that is not extra (extra, extra_unprobed) is a line of the ground truth; the file has a header line
  need_nonzero "call rows classified" "$(awk -F'\t' 'NR > 1 && $6 != "extra" && $6 != "extra_unprobed" { n++ } END { print n + 0 }' "$tsv")"
  local bad
  bad=$(awk -F'\t' -v ok="$classes" 'BEGIN { n = split(ok, a, " "); for (i = 1; i <= n; i++) k[a[i]] = 1 } NR > 1 && !($6 in k) { print NR ": " $0 }' "$tsv" | head -5)
  [ -z "$bad" ] || die "calls.tsv has rows that are not classified:
$bad"
  local l
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  for l in "${langs[@]}"; do
    need_nonzero "call rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l && $6 != "extra" && $6 != "extra_unprobed" { n++ } END { print n + 0 }' "$tsv")"
    # the counts of calls.json are those of the rows
    awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { c[$6]++ } END { for (k in c) print k, c[k] }' "$tsv" | sort >"$TMP_DIR/calls-rows.$$"
    jq -r --arg l "$l" '.[$l] | to_entries[] | select(.key != "lines" and .value > 0) | "\(.key) \(.value)"' "$dir/calls.json" | sort >"$TMP_DIR/calls-json.$$"
    cmp -s "$TMP_DIR/calls-rows.$$" "$TMP_DIR/calls-json.$$" || die "the counts of calls.json ($l) differ from the rows of calls.tsv"
    [ "$(jq --arg l "$l" '.[$l].lines' "$dir/calls.json")" = "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l && $6 != "extra" && $6 != "extra_unprobed" { n++ } END { print n + 0 }' "$tsv")" ] || die "lines of calls.json ($l) differ from the rows of calls.tsv"
  done
  rm -f "$TMP_DIR/calls-rows.$$" "$TMP_DIR/calls-json.$$"
}
check_rows "$out"
# the counts go into the log too (the first numbers of a change are read from it)
cat "$out/calls-summary.md" >&2

if [ "${BENCH_CALLS_REPEAT:-}" = 1 ]; then
  again=$(mktemp -d "$TMP_DIR/bench-calls-again.XXXXXX")
  trap 'rm -rf "$again"' EXIT
  # not the kept analysis: the second run is a whole one
  env -u BENCH_ANALYSIS_DIR make bench-calls BENCH_OUT="$again"
  check_rows "$again"
  for f in calls.tsv calls.json; do
    cmp -s "$out/$f" "$again/$f" || { diff "$out/$f" "$again/$f" | head -20 >&2 || true; die "$f differs between two runs: the measurement is not deterministic"; }
  done
  log "bench-calls: two runs gave the same calls.tsv and calls.json"
fi
