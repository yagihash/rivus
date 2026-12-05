#!/usr/bin/env bash
# The job bench-flow. Usage: scripts/ci/bench-flow.sh [output directory (default: bench-out)]
# It measures the flow of values (`make bench-flow`) and writes the result into the output directory; the workflow uploads that directory as an
# artifact. The numbers of the classes do not fail the job yet; a measurement that classified no row does.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out}
rm -rf "$out"
# Go only for now: the Dart fixtures of rivus-bench need Dart SDK ^3.14, and the job has 3.13.6 (DART_SDK of ci.yml, a change of the workflow: a follow-up).
# It is named here and in the "languages:" line of summary.md, not skipped by itself; BENCH_LANGS=go,dart (once the SDK is raised) measures both.
export BENCH_LANGS=${BENCH_LANGS:-go}
make bench-flow BENCH_OUT="$out"
# rows.tsv has a header line
need_nonzero "rows classified" "$(awk 'END { print (NR > 1 ? NR - 1 : 0) }' "$out/rows.tsv")"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
