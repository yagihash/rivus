#!/usr/bin/env bash
# A step of the job bench (the part for the axes). Usage: scripts/ci/bench-axes-measure.sh [output directory (default: bench-out/axes)]
# It measures the axes of rivus-bench (axes/<lang>: for each of eight axes of the value flow, a few variants, and in each a flow and its control that differs from it in one
# thing, v0.36.0) with `benchcmp axes` and checks their ratchet (scripts/ci/bench-axes.sh against scripts/bench/baselines/axes; in a pull request against the base's too). The
# output directory gets axes.json, rows.tsv and summary.md (with -numeric-taint, the flags of bench-flow). It is a part of the step of bench-small.sh in the job bench.
# On a push to main ci.yml keeps the directory as an artifact and pages.yml builds the site from it (scripts/ci/pages-merge.sh): Pages measures nothing.
# A measurement that classified no flow row of a language fails.
source "$(dirname "$0")/lib.sh"
out=${1:-bench-out/axes}
rm -rf "$out"
mkdir -p "$out"
export BENCH_LANGS=${BENCH_LANGS:-go,dart}
work=$(mktemp -d "$TMP_DIR/bench-axes-measure.XXXXXX")
trap 'rm -rf "$work"' EXIT
make build
bench=$(scripts/bench/fetch.sh)
bench_sha=$(git -C "$bench" rev-parse HEAD)
rivus_sha=$(git rev-parse HEAD)
# Dart: the extractor is made from this source (as scripts/bench/flow.sh does)
case ",$BENCH_LANGS," in
  *,dart,*) RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh); export RIVUS_DART_EXTRACTOR ;;
esac
# benchcmp is built first and then run (see bench-flow.sh: the messages of the go command must not mix into summary.md)
benchcmp=$work/benchcmp
go build -o "$benchcmp" ./scripts/benchcmp
"$benchcmp" axes -bench "$bench" -rivus "$ROOT/rivus" -lang "$BENCH_LANGS" -tsv "$out/rows.tsv" -json "$out/axes.json" -summary "$work/body.md"
{
  printf '# rivus: the axes of rivus-bench\n\n- rivus: %s\n- rivus-bench: %s\n- languages: %s\n- platform: %s/%s\n- flags: rivus analyze -no-builtin-sources-sinks -no-project-rules -numeric-taint (every row)\n\n' "$rivus_sha" "$bench_sha" "$BENCH_LANGS" "$(uname -s)" "$(uname -m)"
  cat "$work/body.md"
} >"$out/summary.md"
[ -s "$out/summary.md" ] || die "$out/summary.md is empty"
cat "$out/summary.md" >&2
IFS=, read -ra langs <<<"$BENCH_LANGS"
for l in "${langs[@]}"; do
  need_nonzero "axes flow rows classified ($l)" "$(awk -F'\t' -v l="$l" 'NR > 1 && $1 == l { n++ } END { print n + 0 }' "$out/rows.tsv")"
done
# the rows that were not told apart, to the log (CI keeps no file of a pull request): what the numbers of the baseline are made of
{ echo "== flow rows that are silent_miss, uncertain_miss, false_positive or uncertain_false_positive (every row)"; awk -F'\t' '$12 == "silent_miss" || $12 == "uncertain_miss" || $12 == "false_positive" || $12 == "uncertain_false_positive"' "$out/rows.tsv" | cut -f1,2,6,10,11,12,13; } >&2
scripts/ci/bench-axes.sh "$out" "$benchcmp"
