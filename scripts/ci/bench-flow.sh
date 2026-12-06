#!/usr/bin/env bash
# The job bench-flow. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values (`make bench-flow`) and writes the result into the output directory (ci.yml does not upload it; pages.yml runs this script
# itself on a push to main and builds the site from the directory).
# The numbers of the classes are a ratchet (scripts/bench/baseline.json, `benchcmp ratchet`): a worse silent_miss, false_positive or match
# fails, and so does a better one while the baseline is not updated in the same change (`make bench-baseline`). In a pull request ($BASE_SHA is set) the baseline
# itself must not be worse than the one of the base (`benchcmp ratchet -base`); it is a warning, not a failure, only when the change touches
# scripts/benchcmp/** or scripts/bench/rivus-bench.version and no code of the analysis (scripts/ci/bench-base-mode.sh). A measurement that classified no row fails too.
# The flow of values with the default flags (without -numeric-taint; only the rows of type string) is measured too, into <output>/default (rows.tsv, summary.md), after the calls.
# It has a ratchet of its own (scripts/bench/baseline-default.json), checked the same way, and its result goes into <output>/default/summary.md.
# The calls (scripts/ci/bench-calls.sh: calls.tsv, calls.json, calls-summary.md) are measured into the same directory, after the flow of values. They have a ratchet of their own (scripts/bench/calls-baseline.json); a row that
# is not classified, a language with no row, or a worse count fails (the failure is kept to the end, so that the ratchet below is still printed).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
rm -rf "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
# every temporary file of this script lives in one directory, removed when the script ends
work=$(mktemp -d "$TMP_DIR/bench-flow.XXXXXX")
trap 'rm -rf "$work"' EXIT
# the output and the call graph (analyze -graph) of rivus analyze are kept for the calls (same flags and rules): one extraction of a fixture, not two
export BENCH_ANALYSIS_DIR=$work/analysis
mkdir -p "$BENCH_ANALYSIS_DIR"
make bench-flow BENCH_OUT="$out"
# rows.tsv has a header line
need_nonzero "rows classified" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
# every measured language has rows: one that silently has 0 rows must not pass (the first column of rows.tsv is the language)
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
done
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
# the calls: the Dart extractor that make bench-flow compiled just now (same job, same sources) is used again, not compiled a second time
calls_status=0
if [ -z "${RIVUS_DART_EXTRACTOR:-}" ] && [ -x "${BENCH_CACHE:-$TMP_DIR/rivus-bench-cache}/dart/rivus-dart" ] && ! command -v rivus-dart >/dev/null 2>&1; then
  export RIVUS_DART_EXTRACTOR=${BENCH_CACHE:-$TMP_DIR/rivus-bench-cache}/dart/rivus-dart
fi
scripts/ci/bench-calls.sh "$out" || calls_status=$?
# the flow of values with the default flags: its own directory, and no BENCH_ANALYSIS_DIR (the calls read the analysis of the run above, made with -numeric-taint)
default_out=$out/default
BENCH_ANALYSIS_DIR= BENCH_FLOW_FLAGS=default make bench-flow BENCH_OUT="$default_out"
need_nonzero "rows classified (default flags)" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$default_out/rows.tsv")"
for l in "${langs[@]}"; do
  need_nonzero "rows classified (default flags, $l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$default_out/rows.tsv")"
done
[ -s "$default_out/summary.md" ] || die "$default_out/summary.md is empty"
# the ratchet: the counts of the rows against the baseline (a language that is not in the baseline, or not measured, fails)
# its output (the reason of a FAIL too) goes into summary.md, which is built into the site (Pages) and printed to the log; the exit status is the ratchet's
# benchcmp is built first and then run, not `go run`: the messages of the go command (a toolchain that is downloaded, for one) go to stderr and would mix
# into summary.md, which is published as latest/summary.md.
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
ratchet_status=0
ratchet_out=$("$benchcmp" ratchet -rows "$out/rows.tsv" -baseline scripts/bench/baseline.json 2>&1) || ratchet_status=$?
printf '%s\n' "$ratchet_out" | tee -a "$out/summary.md" >&2
default_ratchet_status=0
default_ratchet_out=$("$benchcmp" ratchet -rows "$default_out/rows.tsv" -baseline scripts/bench/baseline-default.json 2>&1) || default_ratchet_status=$?
printf '%s\n' "$default_ratchet_out" | tee -a "$default_out/summary.md" >&2

# the baseline against the baseline of the base: skipped on a push (nothing to compare with); in a pull request a baseline that cannot be read fails
base_status=0
default_base_status=0
default_base_out="benchcmp ratchet -base (default flags): skipped (no BASE_SHA: not a pull request)"
if [ -z "${BASE_SHA:-}" ]; then
  base_out="benchcmp ratchet -base: skipped (no BASE_SHA: not a pull request)"
else
  base_file=$work/base-baseline.json
  # a public repository: no credentials are needed. The checkout has depth 1, so the base commit is fetched.
  if git fetch --quiet --depth=1 origin "$BASE_SHA" && git show "$BASE_SHA:scripts/bench/baseline.json" >"$base_file"; then
    # the files this change touches; when they cannot be known the mode is fail (the stricter one)
    mode=fail
    # the checkout is a merge commit of depth 1 (refs/pull/N/merge): deepen that commit itself (not `origin HEAD`, which is the default branch)
    changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || {
      git fetch --quiet --deepen=500 origin "$(git rev-parse HEAD)" "$BASE_SHA" 2>/dev/null || true
      changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || changed=""
    }
    if [ -n "$changed" ]; then mode=$(printf '%s\n' "$changed" | scripts/ci/bench-base-mode.sh); fi
    warn_args=()
    if [ "$mode" = warn ]; then warn_args=(-warn -rows "$out/rows.tsv"); fi
    base_out=$("$benchcmp" ratchet -base "$base_file" -baseline scripts/bench/baseline.json ${warn_args[@]+"${warn_args[@]}"} 2>&1) || base_status=$?
    # the same for the baseline of the default flags; a base that has none yet (the change that adds it) has nothing to compare with
    default_base_file=$work/base-baseline-default.json
    if git show "$BASE_SHA:scripts/bench/baseline-default.json" >"$default_base_file" 2>/dev/null; then
      default_warn_args=()
      if [ "$mode" = warn ]; then default_warn_args=(-warn -rows "$default_out/rows.tsv"); fi
      default_base_out=$("$benchcmp" ratchet -base "$default_base_file" -baseline scripts/bench/baseline-default.json ${default_warn_args[@]+"${default_warn_args[@]}"} 2>&1) || default_base_status=$?
    else
      default_base_out="benchcmp ratchet -base (default flags): skipped (the base commit has no scripts/bench/baseline-default.json)"
    fi
  else
    base_out="benchcmp ratchet -base: FAIL (could not get scripts/bench/baseline.json of the base commit $BASE_SHA)"
    base_status=1
  fi
fi
printf '%s\n' "$base_out" | tee -a "$out/summary.md" >&2
printf '%s\n' "$default_base_out" | tee -a "$default_out/summary.md" >&2
[ "$calls_status" -eq 0 ] || log "bench-calls failed (exit $calls_status)"
[ "$ratchet_status" -eq 0 ] && [ "$base_status" -ne 0 ] && exit "$base_status"
[ "$ratchet_status" -ne 0 ] && exit "$ratchet_status"
[ "$default_ratchet_status" -ne 0 ] && exit "$default_ratchet_status"
[ "$default_base_status" -ne 0 ] && exit "$default_base_status"
exit "$calls_status"
