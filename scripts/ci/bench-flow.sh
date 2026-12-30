#!/usr/bin/env bash
# A step of the job bench. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values (`make bench-flow`) and writes the result into the output directory (ci.yml uploads it as an artifact on a push to main;
# pages.yml builds the site from the artifacts: scripts/ci/pages-merge.sh).
# The numbers of the classes are a ratchet (scripts/bench/baselines/flow, `benchcmp ratchet`): a worse silent_miss, false_positive or match
# fails, and so does a better one while the baseline is not updated in the same change (`make bench-baseline`); a match_caveat that differs from the baseline
# fails too, either way (it has no worse side: it rises from uncertain_miss and falls to match). In a pull request ($BASE_SHA is set) the baseline
# itself must not be worse than the one of the base (`benchcmp ratchet -base`); it is a warning, not a failure, only when the change touches
# scripts/benchcmp/** or scripts/bench/rivus-bench.version and no code of the analysis (scripts/ci/bench-base-mode.sh). A measurement that classified no row fails too.
# The flow of values with the default flags (without -numeric-taint; only the rows of type string) is measured by the job bench-flow-default (scripts/ci/bench-flow-default.sh), not here.
# The calls (scripts/ci/bench-calls.sh: calls.tsv, calls.json, calls-summary.md) are measured into the same directory, after the flow of values. They have a ratchet of their own (scripts/bench/baselines/calls); a row that
# is not classified, a language with no row, or a worse count fails (the failure is kept to the end, so that the ratchet below is still printed).
# The combos (combos.json, measured by `make bench-flow`) have a ratchet of their own too (scripts/bench/baselines/combos, scripts/ci/bench-combos.sh), run last.
# BENCH_COMBOS=without (the step `Measure the flow of values` of the job bench of ci.yml) leaves the combos out, measure and ratchet: the steps of the job bench measure them (scripts/ci/bench-combos-measure.sh),
# so that bench-flow keeps its time. (the combos are only for a run by hand here.) BENCH_COMBOS=only is not for this script (bench-combos-measure.sh).
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
rm -rf "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
export BENCH_COMBOS=${BENCH_COMBOS:-with}
case "$BENCH_COMBOS" in
  with | without) ;;
  *) die "BENCH_COMBOS must be with or without here (only is scripts/ci/bench-combos-measure.sh)" ;;
esac
# every temporary file of this script lives in one directory, removed when the script ends
work=$(mktemp -d "$TMP_DIR/bench-flow.XXXXXX")
trap 'rm -rf "$work"' EXIT
# the output and the call graph (analyze -db) of rivus analyze are kept for the calls (same flags and rules): one extraction of a fixture, not two
export BENCH_ANALYSIS_DIR=$work/analysis
mkdir -p "$BENCH_ANALYSIS_DIR"
# Dart: the extractor is chosen once, by scripts/bench/dart-extractor.sh alone ($RIVUS_DART_EXTRACTOR as it is; else one made from this source, never a rivus-dart on PATH),
# and kept in the environment, so that make bench-flow and the calls below measure with the same one, not a second compile
case ",$BENCH_LANGS," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac
make bench-flow BENCH_OUT="$out"
# rows.tsv has a header line
need_nonzero "rows classified" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
# every measured language has rows: one that silently has 0 rows must not pass (the first column of rows.tsv is the language)
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
done
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
# the calls (the Dart extractor is the one chosen above)
calls_status=0
bench_run calls scripts/ci/bench-calls.sh "$out" || calls_status=$?
# the ratchet: the counts of the rows against the baseline (a language that is not in the baseline, or not measured, fails)
# its output (the reason of a FAIL too) goes into summary.md, which is built into the site (Pages) and printed to the log; the exit status is the ratchet's
# benchcmp is built first and then run, not `go run`: the messages of the go command (a toolchain that is downloaded, for one) go to stderr and would mix
# into summary.md, which is published as latest/summary.md.
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
ratchet_status=0
ratchet_out=$("$benchcmp" ratchet -rows "$out/rows.tsv" -baseline scripts/bench/baselines/flow -langs "$BENCH_LANGS" 2>&1) || ratchet_status=$?
printf '%s\n' "$ratchet_out" | tee -a "$out/summary.md" >&2

# the baseline against the baseline of the base: skipped on a push (nothing to compare with); in a pull request a baseline that cannot be read fails
bench_ratchet_base "benchcmp ratchet -base" scripts/bench/baselines/flow "$out/rows.tsv" "$benchcmp" "$work" fail
printf '%s\n' "$base_out" | tee -a "$out/summary.md" >&2
[ "$calls_status" -eq 0 ] || log "bench-calls failed (exit $calls_status)"
# the ratchet of the combos (scripts/ci/bench-combos.sh: combos.json, measured by make bench-flow above, against scripts/bench/baselines/combos)
combos_status=0
if [ "$BENCH_COMBOS" = with ]; then
  bench_run combos scripts/ci/bench-combos.sh "$out" "$benchcmp" || combos_status=$?
else
  log "the combos are not measured here (BENCH_COMBOS=without): the steps of the job bench measure them"
fi
[ "$ratchet_status" -eq 0 ] || bench_note_failure "ratchet of baselines/flow" "$ratchet_out"
[ "$base_status" -eq 0 ] || bench_note_failure "baselines/flow against the base" "$base_out"
[ "$ratchet_status" -eq 0 ] && [ "$base_status" -ne 0 ] && exit "$base_status"
[ "$ratchet_status" -ne 0 ] && exit "$ratchet_status"
[ "$calls_status" -ne 0 ] && exit "$calls_status"
exit "$combos_status"
