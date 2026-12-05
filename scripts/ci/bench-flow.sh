#!/usr/bin/env bash
# The job bench-flow. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values (`make bench-flow`) and writes the result into the output directory; the workflow uploads that directory as an
# artifact. The numbers of the classes do not fail the job yet; a measurement that classified no row does.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
rm -rf "$out"
# Go only for now: rivus does not read the harness of the Dart fixtures of rivus-bench (a relative import outside -C is a file: URI, which the Dart extractor
# never reads: summary.unread, "dependency_not_linked"), so benchcmp stops at the first Dart fixture. BENCH_LANGS=go,dart measures both once rivus reads it.
export BENCH_LANGS=${BENCH_LANGS:-go}
make bench-flow BENCH_OUT="$out"
# rows.tsv has a header line
need_nonzero "rows classified" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
# every measured language has rows: one that silently has 0 rows must not pass (the first column of rows.tsv is the language)
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
done
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
