#!/usr/bin/env bash
# The measurement of the calls in CI. Usage: scripts/ci/bench-calls.sh [output directory (default: bench-out)]
# bench-flow.sh calls it after the flow of values, with the same output directory (it is not a job of its own: ci.yml and pages.yml run bench-flow.sh, so
# neither workflow changes). It runs `make bench-calls` (scripts/bench/calls.sh) and writes calls.tsv, calls.json and calls-summary.md into the directory.
# It fails when no row was classified (in all, and in each language of BENCH_LANGS), when a row has a class that this script does not know (a row that is not
# classified), and when the counts of calls.json do not agree with the rows of calls.tsv.
# The ratchet (scripts/bench/baselines/calls, `benchcmp calls-ratchet`): a worse silent_miss, implicit_no_edge, edge or implicit_edge fails, and so does a
# better one while the baseline is not updated in the same change (`benchcmp calls-ratchet -update`). Its output (the reason of a failure, or the languages and
# the lines it compared) is appended to calls-summary.md. In a pull request ($BASE_SHA is set) the baseline must not be worse than the one of the base
# (`benchcmp calls-ratchet -base`; a warning, not a failure, in the cases of scripts/ci/bench-base-mode.sh). The failure is kept to the end, so that the
# determinism check below still runs. BENCH_CALLS_BASELINE and BENCH_CALLS_BASE_BASELINE name the baseline and the one of the base (for the test).
# BENCH_CALLS_REPEAT=1 runs the measurement a second time and fails unless calls.tsv and calls.json are the same bytes (the check that it is deterministic).
# No secret is given to it.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
command -v jq >/dev/null || die "jq is needed"
mkdir -p "$out"
# every temporary file of this script lives in one directory, removed when the script ends
work=$(mktemp -d "$TMP_DIR/bench-calls.XXXXXX")
trap 'rm -rf "$work"' EXIT
make bench-calls BENCH_OUT="$out"

# the classes of benchcmp (scripts/benchcmp/calls_classify.go); the 6th column of calls.tsv
classes='edge uncertain silent_miss implicit_edge implicit_uncertain implicit_no_edge static_edge static_uncertain static_silent_miss extra extra_unprobed'
check_rows() {
  local dir=$1 tsv=$1/calls.tsv
  [ -s "$tsv" ] || die "$tsv is missing or empty"
  [ -s "$dir/calls.json" ] || die "$dir/calls.json is missing or empty"
  [ -s "$dir/calls-summary.md" ] || die "$dir/calls-summary.md is empty"
  # a row that is not extra (extra, extra_unprobed) and not static (static_*: a line read from the source, counted apart) is a line of the ground truth that ran; the file has a header line
  need_nonzero "call rows classified" "$(awk -F'\t' 'NR > 1 && $6 != "extra" && $6 != "extra_unprobed" && $6 !~ /^static_/ { n++ } END { print n + 0 }' "$tsv")"
  local bad
  bad=$(awk -F'\t' -v ok="$classes" 'BEGIN { n = split(ok, a, " "); for (i = 1; i <= n; i++) k[a[i]] = 1 } NR > 1 && !($6 in k) && shown++ < 5 { print NR ": " $0 }' "$tsv")
  [ -z "$bad" ] || die "calls.tsv has rows that are not classified:
$bad"
  local l
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  for l in "${langs[@]}"; do
    need_nonzero "call rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l && $6 != "extra" && $6 != "extra_unprobed" && $6 !~ /^static_/ { n++ } END { print n + 0 }' "$tsv")"
    # the counts of calls.json are those of the rows
    awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { c[$6]++ } END { for (k in c) print k, c[k] }' "$tsv" | sort >"$work/calls-rows"
    # extra_context is a part of extra (the flow layer's context edges), not a class of its own: no row has it
    jq -r --arg l "$l" '.[$l] | to_entries[] | select(.key != "lines" and .key != "extra_context" and .value > 0) | "\(.key) \(.value)"' "$dir/calls.json" | sort >"$work/calls-json"
    cmp -s "$work/calls-rows" "$work/calls-json" || die "the counts of calls.json ($l) differ from the rows of calls.tsv"
    [ "$(jq --arg l "$l" '.[$l].lines' "$dir/calls.json")" = "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l && $6 != "extra" && $6 != "extra_unprobed" && $6 !~ /^static_/ { n++ } END { print n + 0 }' "$tsv")" ] || die "lines of calls.json ($l) differ from the rows of calls.tsv"
  done
}
check_rows "$out"

# the ratchet: calls.json against the baseline, then the baseline against the one of the base. benchcmp is built first and then run (not `go run`): the
# messages of the go command must not mix into calls-summary.md.
baseline=${BENCH_CALLS_BASELINE:-scripts/bench/baselines/calls}
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
ratchet_status=0
ratchet_out=$("$benchcmp" calls-ratchet -counts "$out/calls.json" -baseline "$baseline" -langs "$BENCH_LANGS" 2>&1) || ratchet_status=$?
# a pass says the languages and the lines it compared: a pass that compared nothing is not a pass
if [ "$ratchet_status" -eq 0 ]; then
  IFS=, read -ra langs <<<"$BENCH_LANGS"
  for l in "${langs[@]}"; do
    case "$ratchet_out" in *"$l: "[1-9]*" lines"*) ;; *) ratchet_status=1; ratchet_out="$ratchet_out
benchcmp calls-ratchet: FAIL (it did not report any line of $l)" ;; esac
  done
fi
base_status=0
base_sha=${BASE_SHA:-}
base_file=${BENCH_CALLS_BASE_BASELINE:-}
if [ -z "$base_file" ] && [ -n "${BASE_SHA:-}" ]; then
  # as bench_ratchet_base: in the merge commit of a pull request the base is its first parent (main of that moment), not $BASE_SHA (see bench_base_sha)
  base_sha=$(bench_base_sha)
  if git fetch --quiet --depth=1 origin "$base_sha" 2>/dev/null; then
    base_file=$work/calls-base
    ext=0
    bench_extract_baseline "$base_sha" scripts/bench/baselines/calls "$base_file" || ext=$?
    if [ "$ext" -eq 2 ]; then
      base_file=
      base_out="benchcmp calls-ratchet -base: skipped (the base commit $base_sha has no scripts/bench/baselines/calls yet)"
    elif [ "$ext" -ne 0 ]; then
      # a baseline that cannot be read is not "none": a half-read one must not be compared with, nor skipped
      base_file=
      base_out="benchcmp calls-ratchet -base: FAIL (could not get scripts/bench/baselines/calls of the base commit $base_sha)"
      base_status=1
    fi
  else
    base_out="benchcmp calls-ratchet -base: FAIL (could not get the base commit $base_sha)"
    base_status=1
  fi
elif [ -z "$base_file" ]; then
  base_out="benchcmp calls-ratchet -base: skipped (no BASE_SHA: not a pull request)"
fi
if [ -n "$base_file" ]; then
  # the files this change touches; when they cannot be known the mode is fail (the stricter one), as in bench-flow.sh
  mode=${BENCH_CALLS_BASE_MODE:-fail}
  if [ -z "${BENCH_CALLS_BASE_MODE:-}" ] && [ -n "${BASE_SHA:-}" ]; then
    changed=$(bench_changed_files "$base_sha")
    if [ -n "$changed" ]; then mode=$(printf '%s\n' "$changed" | scripts/ci/bench-base-mode.sh); fi
  fi
  warn_args=()
  if [ "$mode" = warn ]; then warn_args=(-warn); fi
  base_out=$("$benchcmp" calls-ratchet -base "$base_file" -baseline "$baseline" ${warn_args[@]+"${warn_args[@]}"} 2>&1) || base_status=$?
fi
{
  printf '\n## Ratchet (baselines/calls)\n\n```\n%s\n%s\n```\n' "$ratchet_out" "$base_out"
} >>"$out/calls-summary.md"
# the counts and the ratchet go into the log too (the first numbers of a change are read from it)
cat "$out/calls-summary.md" >&2

if [ "${BENCH_CALLS_REPEAT:-}" = 1 ]; then
  again=$work/again
  mkdir -p "$again"
  # not the kept analysis: the second run is a whole one
  env -u BENCH_ANALYSIS_DIR make bench-calls BENCH_OUT="$again"
  check_rows "$again"
  for f in calls.tsv calls.json; do
    cmp -s "$out/$f" "$again/$f" || { diff "$out/$f" "$again/$f" | head -20 >&2 || true; die "$f differs between two runs: the measurement is not deterministic"; }
  done
  log "bench-calls: two runs gave the same calls.tsv and calls.json"
fi
[ "$ratchet_status" -eq 0 ] || bench_note_failure "ratchet of baselines/calls" "$ratchet_out"
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/calls against the base" "$base_out"
[ "$ratchet_status" -eq 0 ] || die "the calls ratchet failed (see $out/calls-summary.md)"
[ "$base_status" -eq 0 ] || die "the check of baselines/calls against the base failed (see $out/calls-summary.md)"
