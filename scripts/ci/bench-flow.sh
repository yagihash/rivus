#!/usr/bin/env bash
# The job bench-flow. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values (`make bench-flow`) and writes the result into the output directory; the workflow uploads that directory as an
# artifact. The numbers of the classes do not fail the job yet; a measurement that classified no row does.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
rm -rf "$out"
make bench-flow BENCH_OUT="$out"
# rows.tsv has a header line
need_nonzero "rows classified" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
