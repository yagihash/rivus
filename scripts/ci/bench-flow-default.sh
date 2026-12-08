#!/usr/bin/env bash
# The job bench-flow-default. Usage: scripts/ci/bench-flow-default.sh [output directory (default: bench-out/default)]
# It measures the flow of values with the default flags (`BENCH_FLOW_FLAGS=default make bench-flow`: without -numeric-taint, and only the rows of type string; the
# int rows are out of scope, see scripts/benchcmp/README.md) and writes rows.tsv and summary.md into the output directory. It is a job of its own so that
# scripts/ci/bench-flow.sh keeps its time (pages.yml runs both on a push to main and builds the site from bench-out, which holds bench-out/default).
# The numbers are a ratchet (scripts/bench/baseline-default.json, `benchcmp ratchet`), checked as the one of bench-flow.sh is: a worse or a better count fails, and so does a match_caveat that
# differs from the baseline, either way (it has no worse side); in a
# pull request ($BASE_SHA is set) the baseline must not be worse than the base's (skipped when the base has no such file), a warning only for a change of the
# definition of the bench (scripts/ci/bench-base-mode.sh). A measurement that classified no row, or none of a language, fails too.
# The combos of rivus-bench are measured here with the default flags too (their rows of type string; Go from rivus-bench v0.9.0), and checked against the side
# flow_default of scripts/bench/combos-baseline.json (scripts/ci/bench-combos.sh with BENCH_FLOW_FLAGS=default). The tables of the combos are printed to the log.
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
[ -s "$out/combos.json" ] || die "$out/combos.json is missing or empty"
# the section of the combos (per language and context) goes to the log: CI keeps no file of this job
sed -n '/^## 組み合わせ/,$p' "$out/summary.md" >&2

# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
ratchet_status=0
ratchet_out=$("$benchcmp" ratchet -rows "$out/rows.tsv" -baseline scripts/bench/baseline-default.json -langs "$BENCH_LANGS" 2>&1) || ratchet_status=$?
printf '%s\n' "$ratchet_out" | tee -a "$out/summary.md" >&2

bench_ratchet_base "benchcmp ratchet -base (default flags)" scripts/bench/baseline-default.json "$out/rows.tsv" "$benchcmp" "$work" skip
printf '%s\n' "$base_out" | tee -a "$out/summary.md" >&2
# the combos: make bench-flow measured their rows of type string into combos.json (benchcmp combos -default-flags -calls=false); their ratchet is the
# side flow_default of scripts/bench/combos-baseline.json (scripts/ci/bench-combos.sh, which appends to summary.md)
combos_status=0
BENCH_FLOW_FLAGS=default scripts/ci/bench-combos.sh "$out" "$benchcmp" || combos_status=$?
[ "$ratchet_status" -ne 0 ] && exit "$ratchet_status"
[ "$base_status" -ne 0 ] && exit "$base_status"
exit "$combos_status"
